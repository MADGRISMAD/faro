-- budget_microusd NULL = cuenta sin tope de IA. El gasto se sigue registrando igual.
-- Las cuentas que ya existen quedan sin tope UNA sola vez (las migraciones corren en cada arranque).
-- Las nuevas conservan el crédito de prueba: el registro es público y la IA la paga Hyperion.
ALTER TABLE tenants ALTER COLUMN budget_microusd DROP NOT NULL;
WITH first AS (INSERT INTO faro_once(name) VALUES ('sin-tope') ON CONFLICT DO NOTHING RETURNING 1)
UPDATE tenants SET budget_microusd=NULL WHERE EXISTS (SELECT 1 FROM first);
