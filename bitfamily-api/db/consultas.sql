-- name: BuscarTarea :one
SELECT
    id,
    categoria_id,
    dueno,
    descripcion,
    recompensa,
    estado,
    medio_pago,
    estado_pago,
    referencia_pago,
    comprobante_pago,
    pago_creado_en,
    pago_vence_en,
    pago_confirmado_en,
    pago_anulado_en
FROM tareas
WHERE id = $1;

-- name: GuardarTarea :execrows
UPDATE tareas
SET
    categoria_id = $2,
    dueno = $3,
    descripcion = $4,
    recompensa = $5,
    estado = $6,
    medio_pago = $7,
    estado_pago = $8,
    referencia_pago = $9,
    comprobante_pago = $10,
    pago_creado_en = $11,
    pago_vence_en = $12,
    pago_confirmado_en = $13,
    pago_anulado_en = $14
WHERE id = $1;