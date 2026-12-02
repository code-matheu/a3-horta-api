CREATE TABLE IF NOT EXISTS canteiros (
    id           BIGSERIAL PRIMARY KEY,
    nome         TEXT          NOT NULL,
    area_m2      NUMERIC(8,2)  NOT NULL CHECK (area_m2 > 0 AND area_m2 <= 10000),
    tipo_solo    TEXT          NOT NULL CHECK (tipo_solo IN ('argiloso', 'arenoso', 'humoso', 'misto')),
    responsavel  TEXT          NOT NULL,
    data_criacao DATE          NOT NULL
);

CREATE TABLE IF NOT EXISTS api_keys (
    id         BIGSERIAL PRIMARY KEY,
    key_hash   CHAR(64) NOT NULL UNIQUE,
    criado_em  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
