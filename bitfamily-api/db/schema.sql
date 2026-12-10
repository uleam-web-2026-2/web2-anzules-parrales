CREATE TABLE categorias (
    id bigserial PRIMARY KEY,
    nombre text NOT NULL
);

CREATE TABLE tareas (
    id bigserial PRIMARY KEY,
    categoria_id bigint NOT NULL,
    dueno text NOT NULL DEFAULT '',
    descripcion text NOT NULL,
    recompensa bigint NOT NULL,
    estado text NOT NULL,
    medio_pago text NOT NULL DEFAULT '',
    estado_pago text NOT NULL DEFAULT '',
    referencia_pago text NOT NULL DEFAULT '',
    comprobante_pago text NOT NULL DEFAULT '',
    pago_creado_en timestamptz,
    pago_vence_en timestamptz,
    pago_confirmado_en timestamptz,
    pago_anulado_en timestamptz
);