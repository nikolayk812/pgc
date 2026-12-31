-- A stand-in for the vector extension, which the test server does not have.
CREATE TYPE vector;
CREATE FUNCTION vector_in(cstring) RETURNS vector LANGUAGE internal IMMUTABLE STRICT AS 'textin';
CREATE FUNCTION vector_out(vector) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'textout';
CREATE TYPE vector (INPUT = vector_in, OUTPUT = vector_out);
CREATE FUNCTION vector_distance(vector, vector) RETURNS float8 LANGUAGE sql AS 'SELECT 1.0::float8';
CREATE OPERATOR <-> (LEFTARG = vector, RIGHTARG = vector, FUNCTION = vector_distance);

CREATE TABLE items (id bigserial PRIMARY KEY, embedding vector);
