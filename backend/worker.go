package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
)

type WorkItem struct {
	ID, Tenant, Site, Kind, Article string
	Attempt                         int
	Prompt                          Prompt
	Reserve                         int64
}

func (a *App) claim(ctx context.Context) (*WorkItem, error) {
	tx, e := a.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	var j WorkItem
	var keyword, article sql.NullString
	e = tx.QueryRowContext(ctx, `SELECT j.id,j.tenant_id,j.site_id,j.attempts,j.topic,j.business,j.audience,j.keyword,s.brand_description,s.tone,j.kind,j.article_id,s.name,COALESCE(s.research->>'location',''),COALESCE(s.research->>'sensitive','')='true' FROM jobs j JOIN sites s ON s.id=j.site_id WHERE j.status='queued' AND NOT EXISTS(SELECT 1 FROM jobs r WHERE r.tenant_id=j.tenant_id AND r.status='running') ORDER BY j.created_at FOR UPDATE OF j SKIP LOCKED LIMIT 1`).Scan(&j.ID, &j.Tenant, &j.Site, &j.Attempt, &j.Prompt.Topic, &j.Prompt.Business, &j.Prompt.Audience, &keyword, &j.Prompt.Brand, &j.Prompt.Tone, &j.Kind, &article, &j.Prompt.Name, &j.Prompt.Location, &j.Prompt.Sensitive)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if keyword.Valid {
		j.Prompt.Keyword = keyword.String
	}
	j.Article = article.String
	j.Reserve = reserveAmount(a.Config)
	if j.Kind == "image" {
		j.Reserve = imageReserve
	}
	var result sql.Result
	result, e = tx.ExecContext(ctx, `UPDATE tenants SET reserved_microusd=reserved_microusd+$1 WHERE id=$2 AND COALESCE(budget_microusd-spent_microusd-reserved_microusd>=$1,true)`, j.Reserve, j.Tenant)
	if e != nil {
		return nil, e
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		_, e = tx.ExecContext(ctx, `UPDATE jobs SET status='failed',error_message='Presupuesto insuficiente para reservar la generación',updated_at=now() WHERE id=$1`, j.ID)
		if e != nil {
			return nil, e
		}
		return nil, tx.Commit()
	}
	j.Attempt++
	_, e = tx.ExecContext(ctx, `UPDATE jobs SET status='running',attempts=$1,reserved_microusd=$2,updated_at=now() WHERE id=$3`, j.Attempt, j.Reserve, j.ID)
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return &j, nil
}
func (a *App) recoverStale(ctx context.Context) error {
	tx, e := a.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	rows, e := tx.QueryContext(ctx, `SELECT id,tenant_id,reserved_microusd,attempts FROM jobs WHERE status='running' AND updated_at<now()-interval '2 minutes' FOR UPDATE SKIP LOCKED LIMIT 10`)
	if e != nil {
		return e
	}
	type stale struct {
		id, tenant string
		reserve    int64
		attempts   int
	}
	list := []stale{}
	for rows.Next() {
		var s stale
		if e = rows.Scan(&s.id, &s.tenant, &s.reserve, &s.attempts); e != nil {
			rows.Close()
			return e
		}
		list = append(list, s)
	}
	rows.Close()
	for _, s := range list {
		if _, e = tx.ExecContext(ctx, `UPDATE tenants SET reserved_microusd=reserved_microusd-$1,spent_microusd=spent_microusd+$2 WHERE id=$3`, s.reserve, s.reserve, s.tenant); e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO usage_events(tenant_id,job_id,attempt,model,input_tokens,output_tokens,cost_microusd,status) VALUES($1,$2,$3,$4,0,0,$5,'unknown') ON CONFLICT(job_id,attempt) DO NOTHING`, s.tenant, s.id, s.attempts, a.Config.Model, s.reserve); e != nil {
			return e
		}
		status := "queued"
		if s.attempts >= 2 {
			status = "failed"
		}
		if _, e = tx.ExecContext(ctx, `UPDATE jobs SET status=$1,reserved_microusd=0,error_message='Worker interrumpido; se retuvo la reserva como costo incierto',updated_at=now() WHERE id=$2`, status, s.id); e != nil {
			return e
		}
	}
	return tx.Commit()
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// Sin esto «Cómo» quedaba «c-mo»: las letras con acento del español se pasan a su letra base antes de limpiar.
var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n", "à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u", "ç", "c")

func slug(s string) string {
	s = accents.Replace(strings.ToLower(s))
	s = nonAlnum.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "articulo"
	}
	if len(s) > 100 {
		s = s[:100]
		s = strings.TrimRight(s, "-")
	}
	return s
}

// freeSlug: la dirección corta si está libre en el sitio (también entre las anteriores); si no, «-2», «-3»…
func freeSlug(ctx context.Context, tx *sql.Tx, site, base, fallback string) (string, error) {
	for i := 1; i <= 9; i++ {
		s := base
		if i > 1 {
			s = fmt.Sprintf("%s-%d", base, i)
		}
		var taken bool
		e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM articles WHERE site_id=$1 AND slug=$2) OR EXISTS(SELECT 1 FROM article_slug_aliases WHERE site_id=$1 AND old_slug=$2)`, site, s).Scan(&taken)
		if e != nil {
			return "", e
		}
		if !taken {
			return s, nil
		}
	}
	return base + "-" + fallback, nil
}

func (a *App) finish(ctx context.Context, j *WorkItem, p ProviderResult) error {
	tx, e := a.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var status string
	var attempt int
	e = tx.QueryRowContext(ctx, `SELECT status,attempts FROM jobs WHERE id=$1 FOR UPDATE`, j.ID).Scan(&status, &attempt)
	if e != nil {
		return e
	}
	if status != "running" || attempt != j.Attempt {
		return fmt.Errorf("job cambió de estado durante la llamada")
	}
	cost := actualCost(a.Config, p.InputTokens, p.OutputTokens)
	usageStatus := "measured"
	if p.Err != nil && p.InputTokens == 0 && p.OutputTokens == 0 && p.Unknown {
		cost = j.Reserve
		usageStatus = "unknown"
	}
	if cost > j.Reserve {
		return fmt.Errorf("uso mayor que reserva: requiere conciliación")
	}
	_, e = tx.ExecContext(ctx, `UPDATE tenants SET reserved_microusd=reserved_microusd-$1,spent_microusd=spent_microusd+$2 WHERE id=$3`, j.Reserve, cost, j.Tenant)
	if e != nil {
		return e
	}
	if cost > 0 {
		_, e = tx.ExecContext(ctx, `INSERT INTO usage_events(tenant_id,job_id,attempt,model,input_tokens,output_tokens,cost_microusd,status) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, j.Tenant, j.ID, j.Attempt, a.Config.Model, p.InputTokens, p.OutputTokens, cost, usageStatus)
		if e != nil {
			return e
		}
	}
	if p.Err != nil {
		jobStatus := "queued"
		if j.Attempt >= 2 {
			jobStatus = "failed"
		}
		_, e = tx.ExecContext(ctx, `UPDATE jobs SET status=$1,reserved_microusd=0,error_message=$2,updated_at=now() WHERE id=$3`, jobStatus, p.Err.Error(), j.ID)
		if e != nil {
			return e
		}
		return tx.Commit()
	}
	g := p.Article
	g.Content, e = sanitize(g.Content)
	if e != nil || !valid(g.Title, 180) || !valid(g.MetaDescription, 320) || !valid(g.Summary, 1000) {
		jobStatus := "queued"
		if j.Attempt >= 2 {
			jobStatus = "failed"
		}
		_, e = tx.ExecContext(ctx, `UPDATE jobs SET status=$1,reserved_microusd=0,error_message='Gemini devolvió contenido inválido',updated_at=now() WHERE id=$2`, jobStatus, j.ID)
		if e != nil {
			return e
		}
		return tx.Commit()
	}
	body, _ := json.Marshal(g.Content)
	// lo que no se puede respaldar (cifras, promesas, estudios) no se publica solo: queda en borrador con la nota
	notes := review(g, j.Prompt.Brand+"\n"+j.Prompt.Business)
	notesJSON, _ := json.Marshal(notes)
	articleSlug, e := freeSlug(ctx, tx, j.Site, shortSlug(g.Title), j.ID[:8])
	if e != nil {
		return e
	}
	var article string
	e = tx.QueryRowContext(ctx, `INSERT INTO articles(tenant_id,site_id,job_id,title,slug,meta_description,summary,content,status,published_at,review_notes) SELECT $1,$2,$3,$4,$5,$6,$7,$8,CASE WHEN s.autopilot AND s.auto_publish AND $9 THEN 'published' ELSE 'draft' END,CASE WHEN s.autopilot AND s.auto_publish AND $9 THEN now() END,$10 FROM sites s WHERE s.id=$2 RETURNING id`, j.Tenant, j.Site, j.ID, clean(g.Title, 180), articleSlug, clean(trimMeta(g.MetaDescription), 320), clean(g.Summary, 1000), body, wordCount(g.Content) >= minAutoWords && len(notes) == 0, notesJSON).Scan(&article)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, `UPDATE jobs SET status='done',reserved_microusd=0,article_id=$1,error_message=NULL,updated_at=now() WHERE id=$2`, article, j.ID)
	if e != nil {
		return e
	}
	if a.Config.ImageModel != "" { // una imagen por artículo (si el cliente no la apagó), en su propio job para medir y limitar su costo
		_, e = tx.ExecContext(ctx, `INSERT INTO jobs(tenant_id,site_id,idempotency_key,topic,business,audience,kind,article_id) SELECT $1,$2,$3,$4,$5,$6,'image',$7 FROM sites WHERE id=$2 AND images_enabled ON CONFLICT(tenant_id,idempotency_key) DO NOTHING`, j.Tenant, j.Site, "img-"+article, clean(g.Title, 180), j.Prompt.Business, j.Prompt.Audience, article)
		if e != nil {
			return e
		}
	}
	return tx.Commit()
}
func (a *App) Work(ctx context.Context) {
	lastRecovery, lastAutopilot, lastSocial := time.Time{}, time.Time{}, time.Time{}
	for {
		if ctx.Err() != nil {
			return
		}
		if time.Since(lastRecovery) > time.Minute {
			if e := a.recoverStale(ctx); e != nil {
				slog.Error("Recuperación de jobs", "error", e)
			}
			lastRecovery = time.Now()
		}
		if time.Since(lastSocial) > 30*time.Second {
			if e := a.socialTick(ctx); e != nil {
				slog.Error("Facebook", "error", e)
			}
			lastSocial = time.Now()
		}
		if time.Since(lastAutopilot) > 5*time.Minute {
			if e := a.autopilotTick(ctx); e != nil {
				slog.Error("Autopiloto", "error", e)
			}
			go func() { // en segundo plano: no frena la cola de artículos
				if e := a.autoVerify(ctx); e != nil {
					slog.Error("Verificación de conexión", "error", e)
				}
			}()
			lastAutopilot = time.Now()
		}
		j, e := a.claim(ctx)
		if e != nil {
			slog.Error("Cola", "error", e)
			time.Sleep(2 * time.Second)
			continue
		}
		if j == nil {
			time.Sleep(700 * time.Millisecond)
			continue
		}
		if j.Kind == "research" {
			a.runResearch(ctx, j)
			continue
		}
		if j.Kind == "image" {
			a.runImage(ctx, j)
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		p := a.Provider.Create(callCtx, j.Prompt, a.Config)
		cancel()
		if e = a.finish(ctx, j, p); e != nil {
			slog.Error("No se pudo completar el job", "error", e)
		}
	}
}

// Un artículo corto o flaco no se publica solo: queda en borrador. (ponytail: solo cuenta palabras; la calidad real la juzga una persona)
var minAutoWords = 500

func wordCount(c Content) int {
	n := len(strings.Fields(c.Intro))
	for _, s := range c.Sections {
		n += len(strings.Fields(s.Heading))
		for _, p := range s.Paragraphs {
			n += len(strings.Fields(p))
		}
		for _, b := range s.Bullets {
			n += len(strings.Fields(b))
		}
	}
	return n
}
