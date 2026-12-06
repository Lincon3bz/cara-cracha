-- +goose Up
CREATE TABLE pessoas(
    id          integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,       
    evento_id   integer NOT NULL REFERENCES eventos (id) ON DELETE CASCADE ,
    nome        text NOT NULL
);

CREATE TABLE fotos(
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pessoa_id integer NOT NULL REFERENCES pessoas (id) ON DELETE CASCADE,
    arquivo text NOT NULL UNIQUE
);

CREATE INDEX pessoas_evento_id_idx ON pessoas (evento_id);
CREATE INDEX fotos_pessoa_id_idx ON fotos (pessoa_id);

-- +goose Down
DROP TABLE fotos;
DROP TABLE pessoas;
