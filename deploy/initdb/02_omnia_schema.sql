--
-- PostgreSQL database dump
--

\restrict 9bfQ9oh6nw6FZoatLPAaLe5sN0sUwJYPKoGL091v31sV5L6g3xQjIQCrOG5vwO6

-- Dumped from database version 17.12 (Debian 17.12-1.pgdg12+1)
-- Dumped by pg_dump version 17.12 (Debian 17.12-1.pgdg12+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: catalogos; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA catalogos;


--
-- Name: hexafac; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA hexafac;


--
-- Name: salud; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA salud;


--
-- Name: security; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA security;


--
-- Name: vector; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS vector WITH SCHEMA public;


--
-- Name: EXTENSION vector; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON EXTENSION vector IS 'vector data type and ivfflat and hnsw access methods';


--
-- Name: omnia_guard_ledger_trigger_drop(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.omnia_guard_ledger_trigger_drop() RETURNS event_trigger
    LANGUAGE plpgsql
    AS $$
    DECLARE dropped record;
    BEGIN
        IF current_setting('app.ledger_maintenance', true) = 'on' THEN
            RETURN;
        END IF;

        FOR dropped IN SELECT * FROM pg_event_trigger_dropped_objects() LOOP
            IF dropped.object_type = 'trigger' AND dropped.original
                AND dropped.address_names[array_length(dropped.address_names, 1)] = ANY (ARRAY['security_audit_append_only','public_security_audit_events_no_truncate','rrhh_movimientos_laborales_immutable','public_rrhh_movimientos_laborales_no_truncate','ece_audit_ledger_append_only','salud_ece_audit_logs_no_truncate','encuentros_clinicos_immutable','salud_encuentros_clinicos_no_truncate','notas_clinicas_immutable','salud_notas_clinicas_no_truncate','enmiendas_clinicas_immutable','salud_enmiendas_clinicas_no_truncate','consentimientos_immutable','salud_consentimientos_no_truncate','farmacia_movimientos_immutable','salud_farmacia_movimientos_no_truncate','cobros_inmutables','salud_cobros_no_truncate']) THEN
                RAISE EXCEPTION 'Los triggers de los libros inmutables no se pueden eliminar';
            END IF;
        END LOOP;
    END;
    $$;


--
-- Name: omnia_guard_ledger_trigger_state(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.omnia_guard_ledger_trigger_state() RETURNS event_trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
        IF current_setting('app.ledger_maintenance', true) = 'on' THEN
            RETURN;
        END IF;

        IF EXISTS (
            SELECT 1 FROM pg_trigger
            WHERE NOT tgisinternal AND tgname = ANY (ARRAY['security_audit_append_only','public_security_audit_events_no_truncate','rrhh_movimientos_laborales_immutable','public_rrhh_movimientos_laborales_no_truncate','ece_audit_ledger_append_only','salud_ece_audit_logs_no_truncate','encuentros_clinicos_immutable','salud_encuentros_clinicos_no_truncate','notas_clinicas_immutable','salud_notas_clinicas_no_truncate','enmiendas_clinicas_immutable','salud_enmiendas_clinicas_no_truncate','consentimientos_immutable','salud_consentimientos_no_truncate','farmacia_movimientos_immutable','salud_farmacia_movimientos_no_truncate','cobros_inmutables','salud_cobros_no_truncate']) AND tgenabled <> 'O'
        ) THEN
            RAISE EXCEPTION 'Los triggers de los libros inmutables no se pueden desactivar';
        END IF;
    END;
    $$;


--
-- Name: prevent_general_movement_mutation(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.prevent_general_movement_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
        RAISE EXCEPTION 'El libro del almacén general es inmutable';
    END;
    $$;


--
-- Name: prevent_hr_history_mutation(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.prevent_hr_history_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
        RAISE EXCEPTION 'HR history is immutable';
    END;
    $$;


--
-- Name: prevent_ledger_truncate(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.prevent_ledger_truncate() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
        RAISE EXCEPTION 'El libro inmutable %.% no admite TRUNCATE', TG_TABLE_SCHEMA, TG_TABLE_NAME;
    END;
    $$;


--
-- Name: prevent_security_audit_mutation(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.prevent_security_audit_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN RAISE EXCEPTION 'Security audit events are append-only'; END;
    $$;


--
-- Name: clinical_evidence_immutable(); Type: FUNCTION; Schema: salud; Owner: -
--

CREATE FUNCTION salud.clinical_evidence_immutable() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN RAISE EXCEPTION 'La evidencia clínica es inmutable'; END;
    $$;


--
-- Name: cobros_inmutables(); Type: FUNCTION; Schema: salud; Owner: -
--

CREATE FUNCTION salud.cobros_inmutables() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'Los cobros no se eliminan; cancélelos con un motivo.';
    END IF;
    IF (NEW.tenant_id, NEW.paciente_id, NEW.profesional_id, NEW.monto, NEW.metodo, NEW.plazo_meses,
        NEW.porcentaje_comision_bancaria, NEW.comision_bancaria, NEW.monto_neto, NEW.esquema_pago,
        NEW.porcentaje_honorario, NEW.honorario_medico, NEW.cobrado_por, NEW.cobrado_en)
       IS DISTINCT FROM
       (OLD.tenant_id, OLD.paciente_id, OLD.profesional_id, OLD.monto, OLD.metodo, OLD.plazo_meses,
        OLD.porcentaje_comision_bancaria, OLD.comision_bancaria, OLD.monto_neto, OLD.esquema_pago,
        OLD.porcentaje_honorario, OLD.honorario_medico, OLD.cobrado_por, OLD.cobrado_en) THEN
        RAISE EXCEPTION 'Los importes e instantáneas de un cobro son inmutables.';
    END IF;
    IF OLD.estado = 'cancelado' AND NEW.estado <> 'cancelado' THEN
        RAISE EXCEPTION 'Un cobro cancelado no puede reactivarse.';
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: cobros_iva_inmutable(); Type: FUNCTION; Schema: salud; Owner: -
--

CREATE FUNCTION salud.cobros_iva_inmutable() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF (NEW.comision_bancaria_base, NEW.iva_comision_bancaria) IS DISTINCT FROM
       (OLD.comision_bancaria_base, OLD.iva_comision_bancaria) THEN
        RAISE EXCEPTION 'El desglose de IVA del cobro es inmutable.';
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: prevent_ece_audit_ledger_mutation(); Type: FUNCTION; Schema: salud; Owner: -
--

CREATE FUNCTION salud.prevent_ece_audit_ledger_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
        RAISE EXCEPTION 'The ECE audit ledger is append-only';
    END;
    $$;


--
-- Name: prevent_pharmacy_movement_mutation(); Type: FUNCTION; Schema: salud; Owner: -
--

CREATE FUNCTION salud.prevent_pharmacy_movement_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
        RAISE EXCEPTION 'Pharmacy movements are immutable';
    END;
    $$;


--
-- Name: prevent_signed_clinical_record_mutation(); Type: FUNCTION; Schema: salud; Owner: -
--

CREATE FUNCTION salud.prevent_signed_clinical_record_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
        IF TG_TABLE_NAME = 'enmiendas_clinicas' THEN
            RAISE EXCEPTION 'Signed clinical records are immutable';
        END IF;

        IF OLD.estado = 'firmado' THEN
            RAISE EXCEPTION 'Signed clinical records are immutable';
        END IF;

        IF TG_OP = 'DELETE' THEN
            RETURN OLD;
        END IF;

        RETURN NEW;
    END;
    $$;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: cie9mc_procedimientos; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.cie9mc_procedimientos (
    id bigint NOT NULL,
    clave character varying(15) NOT NULL,
    capitulo character varying(10),
    nombre character varying(300) NOT NULL,
    sexo_permitido character varying(5),
    edad_minima character varying(15),
    edad_maxima character varying(15),
    principal character varying(10),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: cie9mc_procedimientos_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.cie9mc_procedimientos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cie9mc_procedimientos_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.cie9mc_procedimientos_id_seq OWNED BY catalogos.cie9mc_procedimientos.id;


--
-- Name: cif_discapacidad; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.cif_discapacidad (
    id bigint NOT NULL,
    clave character varying(25) NOT NULL,
    descripcion character varying(300) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: cif_discapacidad_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.cif_discapacidad_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cif_discapacidad_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.cif_discapacidad_id_seq OWNED BY catalogos.cif_discapacidad.id;


--
-- Name: codigos_postales; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.codigos_postales (
    id bigint NOT NULL,
    codigo_postal character varying(5) NOT NULL,
    asentamiento character varying(200) NOT NULL,
    tipo_asentamiento character varying(100),
    entidad_clave character varying(2),
    municipio_clave character varying(3),
    cvegeo_municipio character varying(5),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: codigos_postales_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.codigos_postales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: codigos_postales_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.codigos_postales_id_seq OWNED BY catalogos.codigos_postales.id;


--
-- Name: dgis_catalogos_generales; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.dgis_catalogos_generales (
    id bigint NOT NULL,
    tipo character varying(50) NOT NULL,
    clave character varying(30) NOT NULL,
    nombre character varying(255) NOT NULL,
    metadatos jsonb,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: dgis_catalogos_generales_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.dgis_catalogos_generales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: dgis_catalogos_generales_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.dgis_catalogos_generales_id_seq OWNED BY catalogos.dgis_catalogos_generales.id;


--
-- Name: entidades_federativas; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.entidades_federativas (
    clave character varying(2) NOT NULL,
    nombre character varying(120) NOT NULL,
    abreviatura character varying(10) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: establecimientos_clues; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.establecimientos_clues (
    id bigint NOT NULL,
    clues character varying(15) NOT NULL,
    clave_institucion character varying(20),
    nombre_institucion character varying(150),
    entidad_clave character varying(2),
    municipio_clave character varying(3),
    localidad_clave character varying(4),
    jurisdiccion_clave character varying(10),
    tipo_establecimiento character varying(100),
    tipologia_clave character varying(20),
    nombre_tipologia character varying(150),
    nombre_unidad character varying(255),
    estatus_operacion character varying(60),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: establecimientos_clues_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.establecimientos_clues_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: establecimientos_clues_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.establecimientos_clues_id_seq OWNED BY catalogos.establecimientos_clues.id;


--
-- Name: formacion_academica; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.formacion_academica (
    id bigint NOT NULL,
    clave character varying(10) NOT NULL,
    nombre character varying(150) NOT NULL,
    agrupacion character varying(100),
    grado character varying(20),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: formacion_academica_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.formacion_academica_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: formacion_academica_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.formacion_academica_id_seq OWNED BY catalogos.formacion_academica.id;


--
-- Name: lenguas_indigenas; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.lenguas_indigenas (
    id bigint NOT NULL,
    clave_familia character varying(10),
    familia character varying(120),
    clave_grupo character varying(10),
    grupo character varying(120),
    clave_lengua character varying(15) NOT NULL,
    lengua character varying(150) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: lenguas_indigenas_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.lenguas_indigenas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: lenguas_indigenas_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.lenguas_indigenas_id_seq OWNED BY catalogos.lenguas_indigenas.id;


--
-- Name: localidades; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.localidades (
    id bigint NOT NULL,
    entidad_clave character varying(2) NOT NULL,
    municipio_clave character varying(3) NOT NULL,
    localidad_clave character varying(4) NOT NULL,
    cvegeo character varying(9) NOT NULL,
    nombre character varying(200) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: localidades_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.localidades_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: localidades_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.localidades_id_seq OWNED BY catalogos.localidades.id;


--
-- Name: municipios; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.municipios (
    id bigint NOT NULL,
    entidad_clave character varying(2) NOT NULL,
    municipio_clave character varying(3) NOT NULL,
    cvegeo character varying(5) NOT NULL,
    nombre character varying(150) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: municipios_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.municipios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: municipios_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.municipios_id_seq OWNED BY catalogos.municipios.id;


--
-- Name: nacionalidades; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.nacionalidades (
    id bigint NOT NULL,
    codigo_pais character varying(10),
    pais character varying(120) NOT NULL,
    clave_nacionalidad character varying(10) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: nacionalidades_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.nacionalidades_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: nacionalidades_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.nacionalidades_id_seq OWNED BY catalogos.nacionalidades.id;


--
-- Name: religiones; Type: TABLE; Schema: catalogos; Owner: -
--

CREATE TABLE catalogos.religiones (
    id bigint NOT NULL,
    clave_credo character varying(10),
    credo character varying(100),
    clave_grupo character varying(10),
    grupo character varying(120),
    clave_denominacion character varying(15),
    denominacion character varying(150),
    clave_religion character varying(20) NOT NULL,
    religion character varying(200) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: religiones_id_seq; Type: SEQUENCE; Schema: catalogos; Owner: -
--

CREATE SEQUENCE catalogos.religiones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: religiones_id_seq; Type: SEQUENCE OWNED BY; Schema: catalogos; Owner: -
--

ALTER SEQUENCE catalogos.religiones_id_seq OWNED BY catalogos.religiones.id;


--
-- Name: almacen_categorias; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.almacen_categorias (
    id bigint NOT NULL,
    tenant_id bigint,
    clave character varying(50) NOT NULL,
    nombre character varying(100) NOT NULL,
    descripcion character varying(255),
    es_medico boolean DEFAULT false NOT NULL,
    color_badge character varying(30) DEFAULT 'slate'::character varying NOT NULL,
    es_sistema boolean DEFAULT false NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.almacen_categorias FORCE ROW LEVEL SECURITY;


--
-- Name: almacen_categorias_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.almacen_categorias_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: almacen_categorias_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.almacen_categorias_id_seq OWNED BY public.almacen_categorias.id;


--
-- Name: almacen_general_existencias; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.almacen_general_existencias (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    almacen_id bigint NOT NULL,
    articulo_id bigint NOT NULL,
    lote character varying(60),
    fecha_caducidad date,
    cantidad_disponible integer DEFAULT 0 NOT NULL,
    costo_unitario numeric(12,4),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT almacen_general_existencias_cantidad_check CHECK ((cantidad_disponible >= 0))
);

ALTER TABLE ONLY public.almacen_general_existencias FORCE ROW LEVEL SECURITY;


--
-- Name: almacen_general_existencias_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.almacen_general_existencias_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: almacen_general_existencias_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.almacen_general_existencias_id_seq OWNED BY public.almacen_general_existencias.id;


--
-- Name: almacen_general_movimientos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.almacen_general_movimientos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    almacen_id bigint NOT NULL,
    articulo_id bigint NOT NULL,
    existencia_id bigint NOT NULL,
    realizado_por bigint NOT NULL,
    tipo character varying(25) NOT NULL,
    cantidad integer NOT NULL,
    saldo integer NOT NULL,
    costo_unitario numeric(12,4),
    motivo character varying(500) NOT NULL,
    metadatos jsonb,
    ocurrido_en timestamp(0) without time zone NOT NULL,
    hash_anterior character varying(64),
    movimiento_hash character varying(64) NOT NULL,
    created_at timestamp(0) without time zone,
    CONSTRAINT almacen_general_movimientos_cantidad_check CHECK (((cantidad > 0) AND (saldo >= 0))),
    CONSTRAINT almacen_general_movimientos_tipo_check CHECK (((tipo)::text = ANY ((ARRAY['entrada'::character varying, 'salida'::character varying, 'ajuste'::character varying, 'transferencia_salida'::character varying, 'transferencia_entrada'::character varying, 'consumo_interno'::character varying, 'venta'::character varying, 'devolucion_venta'::character varying, 'devolucion'::character varying])::text[])))
);

ALTER TABLE ONLY public.almacen_general_movimientos FORCE ROW LEVEL SECURITY;


--
-- Name: almacen_general_movimientos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.almacen_general_movimientos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: almacen_general_movimientos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.almacen_general_movimientos_id_seq OWNED BY public.almacen_general_movimientos.id;


--
-- Name: articulos_generales; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.articulos_generales (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    clave character varying(40) NOT NULL,
    nombre character varying(255) NOT NULL,
    categoria character varying(30) NOT NULL,
    unidad character varying(20) DEFAULT 'pieza'::character varying NOT NULL,
    uso_venta boolean DEFAULT false NOT NULL,
    uso_autoconsumo boolean DEFAULT true NOT NULL,
    costo_compra numeric(12,2) NOT NULL,
    precio_venta numeric(12,2),
    tasa_iva numeric(5,4) DEFAULT 0.16 NOT NULL,
    iva_validado_por bigint,
    iva_validado_en timestamp(0) without time zone,
    maneja_lote boolean DEFAULT false NOT NULL,
    stock_minimo integer DEFAULT 0 NOT NULL,
    codigo_barras character varying(64),
    clave_prod_serv character varying(8),
    clave_unidad character varying(3),
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT articulos_generales_montos_check CHECK (((costo_compra >= (0)::numeric) AND ((precio_venta IS NULL) OR (precio_venta >= (0)::numeric)) AND (stock_minimo >= 0))),
    CONSTRAINT articulos_generales_precio_check CHECK (((NOT uso_venta) OR (precio_venta IS NOT NULL))),
    CONSTRAINT articulos_generales_uso_check CHECK ((uso_venta OR uso_autoconsumo))
);

ALTER TABLE ONLY public.articulos_generales FORCE ROW LEVEL SECURITY;


--
-- Name: articulos_generales_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.articulos_generales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: articulos_generales_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.articulos_generales_id_seq OWNED BY public.articulos_generales.id;


--
-- Name: cache; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cache (
    key character varying(255) NOT NULL,
    value text NOT NULL,
    expiration integer NOT NULL
);


--
-- Name: cache_locks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cache_locks (
    key character varying(255) NOT NULL,
    owner character varying(255) NOT NULL,
    expiration integer NOT NULL
);


--
-- Name: catalogo_unidades_medida; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.catalogo_unidades_medida (
    id bigint NOT NULL,
    tenant_id bigint,
    clave_sat character varying(10),
    nombre character varying(100) NOT NULL,
    simbolo character varying(20) NOT NULL,
    descripcion character varying(255),
    es_sistema boolean DEFAULT false NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.catalogo_unidades_medida FORCE ROW LEVEL SECURITY;


--
-- Name: catalogo_unidades_medida_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.catalogo_unidades_medida_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: catalogo_unidades_medida_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.catalogo_unidades_medida_id_seq OWNED BY public.catalogo_unidades_medida.id;


--
-- Name: cliente_documentos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cliente_documentos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    cliente_id bigint NOT NULL,
    modulo_id bigint NOT NULL,
    subido_por_user_id bigint NOT NULL,
    nombre_original character varying(255) NOT NULL,
    ruta_archivo character varying(255) NOT NULL,
    mime_type character varying(255) NOT NULL,
    descripcion text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.cliente_documentos FORCE ROW LEVEL SECURITY;


--
-- Name: cliente_documentos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.cliente_documentos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cliente_documentos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.cliente_documentos_id_seq OWNED BY public.cliente_documentos.id;


--
-- Name: clientes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.clientes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nombre_completo character varying(255) NOT NULL,
    rfc character varying(13),
    email character varying(255),
    telefono character varying(255),
    direccion_fiscal text,
    tipo character varying(255) DEFAULT 'persona'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    regimen_fiscal character varying(10),
    codigo_postal character varying(10),
    uso_cfdi character varying(10),
    CONSTRAINT clientes_tipo_check CHECK (((tipo)::text = ANY ((ARRAY['persona'::character varying, 'empresa'::character varying])::text[])))
);

ALTER TABLE ONLY public.clientes FORCE ROW LEVEL SECURITY;


--
-- Name: clientes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.clientes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: clientes_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.clientes_id_seq OWNED BY public.clientes.id;


--
-- Name: cuenta_movimientos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cuenta_movimientos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    cuenta_id bigint NOT NULL,
    realizado_por bigint NOT NULL,
    tipo character varying(20) NOT NULL,
    concepto text NOT NULL,
    importe numeric(12,2) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    rubro character varying(40) DEFAULT 'general'::character varying NOT NULL
);

ALTER TABLE ONLY public.cuenta_movimientos FORCE ROW LEVEL SECURITY;


--
-- Name: cuenta_movimientos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.cuenta_movimientos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cuenta_movimientos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.cuenta_movimientos_id_seq OWNED BY public.cuenta_movimientos.id;


--
-- Name: cuenta_pagos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cuenta_pagos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    cuenta_id bigint NOT NULL,
    recibido_por bigint NOT NULL,
    importe numeric(12,2) NOT NULL,
    metodo character varying(30) NOT NULL,
    referencia character varying(120),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.cuenta_pagos FORCE ROW LEVEL SECURITY;


--
-- Name: cuenta_pagos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.cuenta_pagos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cuenta_pagos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.cuenta_pagos_id_seq OWNED BY public.cuenta_pagos.id;


--
-- Name: cuentas_paciente; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cuentas_paciente (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    saldo numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    estado character varying(20) DEFAULT 'abierta'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    admision_id bigint,
    urgencias_episodio_id bigint,
    quirofano_caso_id bigint,
    categoria character varying(40) DEFAULT 'hospitalizacion'::character varying NOT NULL,
    factura_uuid character varying(36),
    factura_folio character varying(50),
    metadatos jsonb
);

ALTER TABLE ONLY public.cuentas_paciente FORCE ROW LEVEL SECURITY;


--
-- Name: cuentas_paciente_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.cuentas_paciente_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cuentas_paciente_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.cuentas_paciente_id_seq OWNED BY public.cuentas_paciente.id;


--
-- Name: diagnostico_ordenes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.diagnostico_ordenes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    solicitada_por bigint NOT NULL,
    tipo character varying(30) NOT NULL,
    estudio character varying(150) NOT NULL,
    estado character varying(20) DEFAULT 'solicitada'::character varying NOT NULL,
    indicacion text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.diagnostico_ordenes FORCE ROW LEVEL SECURITY;


--
-- Name: diagnostico_ordenes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.diagnostico_ordenes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: diagnostico_ordenes_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.diagnostico_ordenes_id_seq OWNED BY public.diagnostico_ordenes.id;


--
-- Name: diagnostico_resultados; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.diagnostico_resultados (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    orden_id bigint NOT NULL,
    validado_por bigint,
    resultado text NOT NULL,
    estado character varying(20) DEFAULT 'preliminar'::character varying NOT NULL,
    documento_ruta character varying(255),
    validado_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.diagnostico_resultados FORCE ROW LEVEL SECURITY;


--
-- Name: diagnostico_resultados_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.diagnostico_resultados_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: diagnostico_resultados_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.diagnostico_resultados_id_seq OWNED BY public.diagnostico_resultados.id;


--
-- Name: facturacion_comprobantes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.facturacion_comprobantes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint,
    created_by bigint,
    idempotency_key character varying(100) NOT NULL,
    remote_draft_id character varying(255),
    uuid_sat character varying(36),
    status character varying(20) DEFAULT 'borrador'::character varying NOT NULL,
    document_type character varying(20) DEFAULT 'I'::character varying NOT NULL,
    receiver_rfc character varying(13) NOT NULL,
    receiver_name character varying(255) NOT NULL,
    receiver_email character varying(255),
    receiver_postal_code character varying(5) NOT NULL,
    receiver_fiscal_regime character varying(10) NOT NULL,
    use_cfdi character varying(10) DEFAULT 'G03'::character varying NOT NULL,
    amount numeric(14,2) NOT NULL,
    description character varying(255) NOT NULL,
    provider character varying(255),
    response_payload text,
    error_message text,
    stamped_at timestamp(0) with time zone,
    cancelled_at timestamp(0) with time zone,
    created_at timestamp(0) with time zone,
    updated_at timestamp(0) with time zone,
    attempt_count integer DEFAULT 0 NOT NULL,
    last_attempt_at timestamp(0) with time zone,
    remote_status character varying(40),
    cuenta_id bigint,
    nomina_corrida_id bigint,
    serie character varying(20),
    folio character varying(50),
    cadena_original text,
    sello_emisor text,
    sello_sat text,
    no_certificado_sat character varying(40),
    fecha_timbrado timestamp(0) with time zone,
    xml_sellado text,
    xml_timbrado text,
    tipo_complemento character varying(40) DEFAULT 'ninguno'::character varying,
    detalles_json jsonb
);

ALTER TABLE ONLY public.facturacion_comprobantes FORCE ROW LEVEL SECURITY;


--
-- Name: facturacion_comprobantes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.facturacion_comprobantes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: facturacion_comprobantes_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.facturacion_comprobantes_id_seq OWNED BY public.facturacion_comprobantes.id;


--
-- Name: facturacion_csd; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.facturacion_csd (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    rfc character varying(13) NOT NULL,
    razon_social character varying(255) NOT NULL,
    regimen_fiscal character varying(10) NOT NULL,
    codigo_postal character varying(10) NOT NULL,
    numero_certificado character varying(40) NOT NULL,
    certificado_pem text NOT NULL,
    llave_privada_pem text NOT NULL,
    password_cifrado text NOT NULL,
    valido_desde timestamp(0) without time zone,
    valido_hasta timestamp(0) without time zone,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.facturacion_csd FORCE ROW LEVEL SECURITY;


--
-- Name: facturacion_csd_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.facturacion_csd_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: facturacion_csd_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.facturacion_csd_id_seq OWNED BY public.facturacion_csd.id;


--
-- Name: failed_jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.failed_jobs (
    id bigint NOT NULL,
    uuid character varying(255) NOT NULL,
    connection text NOT NULL,
    queue text NOT NULL,
    payload text NOT NULL,
    exception text NOT NULL,
    failed_at timestamp(0) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: failed_jobs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.failed_jobs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: failed_jobs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.failed_jobs_id_seq OWNED BY public.failed_jobs.id;


--
-- Name: gobierno_acciones_correctivas; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gobierno_acciones_correctivas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    registro_id bigint NOT NULL,
    responsable_id bigint NOT NULL,
    hallazgo text NOT NULL,
    accion_correctiva text NOT NULL,
    fecha_compromiso date NOT NULL,
    estado character varying(25) DEFAULT 'abierta'::character varying NOT NULL,
    evidencia_cierre text,
    cerrada_en timestamp(0) with time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.gobierno_acciones_correctivas FORCE ROW LEVEL SECURITY;


--
-- Name: gobierno_acciones_correctivas_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.gobierno_acciones_correctivas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: gobierno_acciones_correctivas_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.gobierno_acciones_correctivas_id_seq OWNED BY public.gobierno_acciones_correctivas.id;


--
-- Name: gobierno_evidencias; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gobierno_evidencias (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    registro_id bigint NOT NULL,
    cargada_por bigint NOT NULL,
    nombre character varying(180) NOT NULL,
    ruta text NOT NULL,
    hash character varying(64) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.gobierno_evidencias FORCE ROW LEVEL SECURITY;


--
-- Name: gobierno_evidencias_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.gobierno_evidencias_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: gobierno_evidencias_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.gobierno_evidencias_id_seq OWNED BY public.gobierno_evidencias.id;


--
-- Name: gobierno_registros; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gobierno_registros (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    responsable_id bigint,
    tipo character varying(30) NOT NULL,
    nombre character varying(180) NOT NULL,
    estado character varying(25) DEFAULT 'vigente'::character varying NOT NULL,
    vence_en date,
    descripcion text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    metadatos jsonb
);

ALTER TABLE ONLY public.gobierno_registros FORCE ROW LEVEL SECURITY;


--
-- Name: gobierno_registros_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.gobierno_registros_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: gobierno_registros_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.gobierno_registros_id_seq OWNED BY public.gobierno_registros.id;


--
-- Name: hospital_admisiones; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hospital_admisiones (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    cama_id bigint NOT NULL,
    estado character varying(20) DEFAULT 'admitido'::character varying NOT NULL,
    ingreso_en timestamp(0) without time zone NOT NULL,
    alta_en timestamp(0) without time zone,
    resumen_alta text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.hospital_admisiones FORCE ROW LEVEL SECURITY;


--
-- Name: hospital_admisiones_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.hospital_admisiones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: hospital_admisiones_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.hospital_admisiones_id_seq OWNED BY public.hospital_admisiones.id;


--
-- Name: hospital_camas; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hospital_camas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    area character varying(100) NOT NULL,
    codigo character varying(40) NOT NULL,
    estado character varying(20) DEFAULT 'disponible'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.hospital_camas FORCE ROW LEVEL SECURITY;


--
-- Name: hospital_camas_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.hospital_camas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: hospital_camas_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.hospital_camas_id_seq OWNED BY public.hospital_camas.id;


--
-- Name: hospital_traslados; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hospital_traslados (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    admision_id bigint NOT NULL,
    cama_origen_id bigint,
    cama_destino_id bigint NOT NULL,
    realizado_por bigint NOT NULL,
    traslado_en timestamp(0) without time zone NOT NULL,
    motivo text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.hospital_traslados FORCE ROW LEVEL SECURITY;


--
-- Name: hospital_traslados_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.hospital_traslados_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: hospital_traslados_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.hospital_traslados_id_seq OWNED BY public.hospital_traslados.id;


--
-- Name: integracion_eventos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.integracion_eventos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    creado_por bigint,
    estandar character varying(20) NOT NULL,
    tipo character varying(100) NOT NULL,
    direccion character varying(10) DEFAULT 'salida'::character varying NOT NULL,
    estado character varying(20) DEFAULT 'pendiente'::character varying NOT NULL,
    version character varying(20) DEFAULT 'v1'::character varying NOT NULL,
    payload_hash character varying(64) NOT NULL,
    payload text,
    error text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.integracion_eventos FORCE ROW LEVEL SECURITY;


--
-- Name: integracion_eventos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.integracion_eventos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: integracion_eventos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.integracion_eventos_id_seq OWNED BY public.integracion_eventos.id;


--
-- Name: job_batches; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.job_batches (
    id character varying(255) NOT NULL,
    name character varying(255) NOT NULL,
    total_jobs integer NOT NULL,
    pending_jobs integer NOT NULL,
    failed_jobs integer NOT NULL,
    failed_job_ids text NOT NULL,
    options text,
    cancelled_at integer,
    created_at integer NOT NULL,
    finished_at integer
);


--
-- Name: jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.jobs (
    id bigint NOT NULL,
    queue character varying(255) NOT NULL,
    payload text NOT NULL,
    attempts smallint NOT NULL,
    reserved_at integer,
    available_at integer NOT NULL,
    created_at integer NOT NULL
);


--
-- Name: jobs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.jobs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: jobs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.jobs_id_seq OWNED BY public.jobs.id;


--
-- Name: licencia_historial; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.licencia_historial (
    id bigint NOT NULL,
    licencia_id bigint NOT NULL,
    accion character varying(255) NOT NULL,
    detalles text,
    realizado_por bigint NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: licencia_historial_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.licencia_historial_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: licencia_historial_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.licencia_historial_id_seq OWNED BY public.licencia_historial.id;


--
-- Name: licencias; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.licencias (
    id bigint NOT NULL,
    codigo_licencia uuid,
    tenant_id bigint NOT NULL,
    modulo_id bigint NOT NULL,
    fecha_inicio date NOT NULL,
    fecha_fin date NOT NULL,
    limite_usuarios integer DEFAULT 1 NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.licencias FORCE ROW LEVEL SECURITY;


--
-- Name: licencias_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.licencias_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: licencias_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.licencias_id_seq OWNED BY public.licencias.id;


--
-- Name: migrations_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.migrations_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: model_has_permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.model_has_permissions (
    permission_id bigint NOT NULL,
    model_type character varying(255) NOT NULL,
    model_id bigint NOT NULL,
    team_id bigint
);


--
-- Name: model_has_roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.model_has_roles (
    role_id bigint NOT NULL,
    model_type character varying(255) NOT NULL,
    model_id bigint NOT NULL,
    team_id bigint
);


--
-- Name: modulo_plan; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.modulo_plan (
    id bigint NOT NULL,
    plan_id bigint NOT NULL,
    modulo_id bigint NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: modulo_plan_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.modulo_plan_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: modulo_plan_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.modulo_plan_id_seq OWNED BY public.modulo_plan.id;


--
-- Name: modulo_tenant; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.modulo_tenant (
    id bigint NOT NULL,
    modulo_id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.modulo_tenant FORCE ROW LEVEL SECURITY;


--
-- Name: modulo_tenant_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.modulo_tenant_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: modulo_tenant_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.modulo_tenant_id_seq OWNED BY public.modulo_tenant.id;


--
-- Name: modulos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.modulos (
    id bigint NOT NULL,
    nombre character varying(255) NOT NULL,
    slug character varying(255) NOT NULL,
    route_name character varying(255),
    descripcion text,
    icono character varying(255),
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    submenu json
);


--
-- Name: COLUMN modulos.slug; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.modulos.slug IS 'Identificador amigable para URL';


--
-- Name: COLUMN modulos.route_name; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.modulos.route_name IS 'Nombre de la ruta principal del módulo en Laravel';


--
-- Name: modulos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.modulos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: modulos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.modulos_id_seq OWNED BY public.modulos.id;


--
-- Name: nomina_conceptos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.nomina_conceptos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    clave character varying(30) NOT NULL,
    nombre character varying(120) NOT NULL,
    tipo character varying(20) NOT NULL,
    importe_fijo numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.nomina_conceptos FORCE ROW LEVEL SECURITY;


--
-- Name: nomina_conceptos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.nomina_conceptos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: nomina_conceptos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.nomina_conceptos_id_seq OWNED BY public.nomina_conceptos.id;


--
-- Name: nomina_corridas; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.nomina_corridas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    periodo_id bigint NOT NULL,
    estado character varying(20) DEFAULT 'previsualizada'::character varying NOT NULL,
    entrada_hash character varying(64) NOT NULL,
    aprobada_por bigint,
    aprobada_en timestamp(0) without time zone,
    cerrada_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.nomina_corridas FORCE ROW LEVEL SECURITY;


--
-- Name: nomina_corridas_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.nomina_corridas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: nomina_corridas_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.nomina_corridas_id_seq OWNED BY public.nomina_corridas.id;


--
-- Name: nomina_documentos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.nomina_documentos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    corrida_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    tipo character varying(30) NOT NULL,
    uuid character varying(80),
    estado character varying(20) DEFAULT 'pendiente'::character varying NOT NULL,
    contenido text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.nomina_documentos FORCE ROW LEVEL SECURITY;


--
-- Name: nomina_documentos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.nomina_documentos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: nomina_documentos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.nomina_documentos_id_seq OWNED BY public.nomina_documentos.id;


--
-- Name: nomina_partidas; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.nomina_partidas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    corrida_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    concepto_id bigint NOT NULL,
    importe numeric(12,2) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.nomina_partidas FORCE ROW LEVEL SECURITY;


--
-- Name: nomina_partidas_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.nomina_partidas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: nomina_partidas_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.nomina_partidas_id_seq OWNED BY public.nomina_partidas.id;


--
-- Name: nomina_periodos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.nomina_periodos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    inicio date NOT NULL,
    fin date NOT NULL,
    fecha_pago date NOT NULL,
    estado character varying(20) DEFAULT 'abierto'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.nomina_periodos FORCE ROW LEVEL SECURITY;


--
-- Name: nomina_periodos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.nomina_periodos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: nomina_periodos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.nomina_periodos_id_seq OWNED BY public.nomina_periodos.id;


--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    type character varying(255) NOT NULL,
    notifiable_type character varying(255) NOT NULL,
    notifiable_id bigint NOT NULL,
    data jsonb NOT NULL,
    read_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.notifications FORCE ROW LEVEL SECURITY;


--
-- Name: password_reset_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.password_reset_tokens (
    email character varying(255) NOT NULL,
    token character varying(255) NOT NULL,
    created_at timestamp(0) without time zone
);


--
-- Name: permisos_temporales; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.permisos_temporales (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    permission_id bigint NOT NULL,
    motivo character varying(500) NOT NULL,
    vence_en timestamp(0) without time zone NOT NULL,
    otorgado_por bigint NOT NULL,
    revocado_en timestamp(0) without time zone,
    revocado_motivo character varying(120),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.permisos_temporales FORCE ROW LEVEL SECURITY;


--
-- Name: permisos_temporales_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.permisos_temporales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: permisos_temporales_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.permisos_temporales_id_seq OWNED BY public.permisos_temporales.id;


--
-- Name: permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.permissions (
    id bigint NOT NULL,
    name character varying(255) NOT NULL,
    guard_name character varying(255) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: permissions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.permissions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: permissions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.permissions_id_seq OWNED BY public.permissions.id;


--
-- Name: personal_access_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_access_tokens (
    id bigint NOT NULL,
    tokenable_type character varying(255) NOT NULL,
    tokenable_id bigint NOT NULL,
    name text NOT NULL,
    token character varying(64) NOT NULL,
    abilities text,
    last_used_at timestamp(0) without time zone,
    expires_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: personal_access_tokens_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.personal_access_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: personal_access_tokens_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.personal_access_tokens_id_seq OWNED BY public.personal_access_tokens.id;


--
-- Name: planes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.planes (
    id bigint NOT NULL,
    nombre character varying(255) NOT NULL,
    slug character varying(255) NOT NULL,
    descripcion text,
    precio numeric(8,2),
    limite_usuarios integer DEFAULT 1 NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    limite_medicos integer,
    limite_consultorios integer
);


--
-- Name: planes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.planes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: planes_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.planes_id_seq OWNED BY public.planes.id;


--
-- Name: platform_backups; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.platform_backups (
    id bigint NOT NULL,
    filename character varying(255) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying NOT NULL,
    size_bytes bigint,
    sha256 character varying(64),
    toc_entries integer,
    verified_at timestamp(0) without time zone,
    verify_ok boolean,
    error text,
    trigger character varying(20) DEFAULT 'manual'::character varying NOT NULL,
    triggered_by bigint,
    started_at timestamp(0) without time zone,
    finished_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: platform_backups_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.platform_backups_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: platform_backups_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.platform_backups_id_seq OWNED BY public.platform_backups.id;


--
-- Name: platform_mail_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.platform_mail_settings (
    id bigint NOT NULL,
    is_active boolean DEFAULT false NOT NULL,
    host character varying(255) NOT NULL,
    port integer DEFAULT 587 NOT NULL,
    encryption character varying(10) DEFAULT 'tls'::character varying NOT NULL,
    username character varying(255),
    password text,
    from_address character varying(255) NOT NULL,
    from_name character varying(255),
    timeout smallint DEFAULT '15'::smallint NOT NULL,
    last_tested_at timestamp(0) without time zone,
    last_test_ok boolean,
    last_test_message character varying(500),
    updated_by bigint,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: platform_mail_settings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.platform_mail_settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: platform_mail_settings_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.platform_mail_settings_id_seq OWNED BY public.platform_mail_settings.id;


--
-- Name: quirofano_casos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.quirofano_casos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    solicitado_por bigint NOT NULL,
    sala character varying(80),
    procedimiento character varying(180) NOT NULL,
    estado character varying(25) DEFAULT 'solicitado'::character varying NOT NULL,
    programado_en timestamp(0) without time zone,
    checklist jsonb,
    nota_postoperatoria text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.quirofano_casos FORCE ROW LEVEL SECURITY;


--
-- Name: quirofano_casos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.quirofano_casos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: quirofano_casos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.quirofano_casos_id_seq OWNED BY public.quirofano_casos.id;


--
-- Name: role_has_permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.role_has_permissions (
    permission_id bigint NOT NULL,
    role_id bigint NOT NULL
);


--
-- Name: roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.roles (
    id bigint NOT NULL,
    team_id bigint,
    name character varying(255) NOT NULL,
    guard_name character varying(255) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    etiqueta character varying(120),
    descripcion character varying(500),
    plantilla character varying(125),
    bloqueado boolean DEFAULT false NOT NULL
);


--
-- Name: roles_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.roles_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: roles_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.roles_id_seq OWNED BY public.roles.id;


--
-- Name: rrhh_acciones_riesgo; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_acciones_riesgo (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    riesgo_id bigint NOT NULL,
    responsable_id bigint,
    descripcion text NOT NULL,
    fecha_compromiso date,
    fecha_cierre date,
    estado character varying(20) DEFAULT 'abierta'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_acciones_riesgo FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_acciones_riesgo_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_acciones_riesgo_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_acciones_riesgo_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_acciones_riesgo_id_seq OWNED BY public.rrhh_acciones_riesgo.id;


--
-- Name: rrhh_asistencias; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_asistencias (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    turno_id bigint,
    fecha date NOT NULL,
    entrada timestamp(0) without time zone,
    salida timestamp(0) without time zone,
    minutos_extra smallint DEFAULT '0'::smallint NOT NULL,
    estado character varying(20) DEFAULT 'presente'::character varying NOT NULL,
    fuente character varying(30) DEFAULT 'manual'::character varying NOT NULL,
    nota text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_asistencias FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_asistencias_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_asistencias_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_asistencias_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_asistencias_id_seq OWNED BY public.rrhh_asistencias.id;


--
-- Name: rrhh_contratos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_contratos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    tipo character varying(40) NOT NULL,
    inicio date NOT NULL,
    fin date,
    salario_base numeric(12,2) NOT NULL,
    jornada character varying(40),
    estado character varying(20) DEFAULT 'vigente'::character varying NOT NULL,
    motivo_terminacion text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_contratos FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_contratos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_contratos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_contratos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_contratos_id_seq OWNED BY public.rrhh_contratos.id;


--
-- Name: rrhh_cuentas_bancarias; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_cuentas_bancarias (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    banco character varying(120) NOT NULL,
    cuenta_cifrada text NOT NULL,
    clabe_cifrada text,
    titular character varying(180) NOT NULL,
    principal boolean DEFAULT false NOT NULL,
    activa boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_cuentas_bancarias FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_cuentas_bancarias_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_cuentas_bancarias_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_cuentas_bancarias_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_cuentas_bancarias_id_seq OWNED BY public.rrhh_cuentas_bancarias.id;


--
-- Name: rrhh_departamentos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_departamentos (
    id bigint NOT NULL,
    nombre character varying(255) NOT NULL,
    descripcion text,
    es_medico boolean DEFAULT false NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    tenant_id bigint
);

ALTER TABLE ONLY public.rrhh_departamentos FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_departamentos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_departamentos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_departamentos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_departamentos_id_seq OWNED BY public.rrhh_departamentos.id;


--
-- Name: rrhh_documentos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_documentos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    tipo character varying(60) NOT NULL,
    nombre character varying(180) NOT NULL,
    ruta text NOT NULL,
    hash character varying(64) NOT NULL,
    confidencial boolean DEFAULT true NOT NULL,
    metadatos jsonb,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_documentos FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_documentos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_documentos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_documentos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_documentos_id_seq OWNED BY public.rrhh_documentos.id;


--
-- Name: rrhh_empleados; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_empleados (
    id bigint NOT NULL,
    user_id bigint,
    departamento_id bigint NOT NULL,
    puesto_id bigint NOT NULL,
    rfc text,
    curp text,
    nss text,
    telefono text,
    fecha_contratacion date,
    estado character varying(255) DEFAULT 'activo'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    tenant_id bigint,
    reporta_a_id bigint,
    fecha_baja date,
    motivo_baja text,
    modalidad_trabajo character varying(30) DEFAULT 'presencial'::character varying NOT NULL,
    tolerancia_minutos integer DEFAULT 10 NOT NULL,
    pin_asistencia_hash character varying(255)
);

ALTER TABLE ONLY public.rrhh_empleados FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_empleados_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_empleados_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_empleados_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_empleados_id_seq OWNED BY public.rrhh_empleados.id;


--
-- Name: rrhh_incapacidades; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_incapacidades (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    tipo character varying(40) NOT NULL,
    inicio date NOT NULL,
    fin date NOT NULL,
    dias smallint NOT NULL,
    folio character varying(80),
    motivo_cifrado text,
    estado character varying(20) DEFAULT 'registrada'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_incapacidades FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_incapacidades_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_incapacidades_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_incapacidades_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_incapacidades_id_seq OWNED BY public.rrhh_incapacidades.id;


--
-- Name: rrhh_movimientos_laborales; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_movimientos_laborales (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    realizado_por bigint NOT NULL,
    tipo character varying(30) NOT NULL,
    estado_anterior character varying(30),
    estado_nuevo character varying(30) NOT NULL,
    motivo text,
    ocurrido_en timestamp(0) without time zone NOT NULL,
    metadatos jsonb,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_movimientos_laborales FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_movimientos_laborales_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_movimientos_laborales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_movimientos_laborales_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_movimientos_laborales_id_seq OWNED BY public.rrhh_movimientos_laborales.id;


--
-- Name: rrhh_permisos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_permisos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    aprobado_por bigint,
    tipo character varying(40) NOT NULL,
    inicio date NOT NULL,
    fin date NOT NULL,
    dias numeric(6,2) NOT NULL,
    estado character varying(20) DEFAULT 'pendiente'::character varying NOT NULL,
    motivo text NOT NULL,
    observaciones text,
    aprobado_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_permisos FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_permisos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_permisos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_permisos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_permisos_id_seq OWNED BY public.rrhh_permisos.id;


--
-- Name: rrhh_puestos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_puestos (
    id bigint NOT NULL,
    nombre character varying(255) NOT NULL,
    nivel_jerarquico integer DEFAULT 100 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    tenant_id bigint
);

ALTER TABLE ONLY public.rrhh_puestos FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_puestos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_puestos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_puestos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_puestos_id_seq OWNED BY public.rrhh_puestos.id;


--
-- Name: rrhh_riesgos_trabajo; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_riesgos_trabajo (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    reportado_por bigint NOT NULL,
    tipo character varying(30) NOT NULL,
    severidad character varying(20) DEFAULT 'media'::character varying NOT NULL,
    ocurrido_en timestamp(0) without time zone NOT NULL,
    lugar character varying(180),
    descripcion_cifrada text NOT NULL,
    estado character varying(25) DEFAULT 'reportado'::character varying NOT NULL,
    investigado_en timestamp(0) without time zone,
    conclusion_cifrada text,
    reincorporado_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_riesgos_trabajo FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_riesgos_trabajo_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_riesgos_trabajo_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_riesgos_trabajo_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_riesgos_trabajo_id_seq OWNED BY public.rrhh_riesgos_trabajo.id;


--
-- Name: rrhh_saldos_vacaciones; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_saldos_vacaciones (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    anio smallint NOT NULL,
    dias_asignados numeric(6,2) DEFAULT '0'::numeric NOT NULL,
    dias_usados numeric(6,2) DEFAULT '0'::numeric NOT NULL,
    dias_pendientes numeric(6,2) DEFAULT '0'::numeric NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_saldos_vacaciones FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_saldos_vacaciones_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_saldos_vacaciones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_saldos_vacaciones_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_saldos_vacaciones_id_seq OWNED BY public.rrhh_saldos_vacaciones.id;


--
-- Name: rrhh_turnos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.rrhh_turnos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nombre character varying(100) NOT NULL,
    hora_inicio time(0) without time zone NOT NULL,
    hora_fin time(0) without time zone NOT NULL,
    dia_inicio smallint DEFAULT '1'::smallint NOT NULL,
    dia_fin smallint DEFAULT '5'::smallint NOT NULL,
    minutos_jornada smallint DEFAULT '480'::smallint NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.rrhh_turnos FORCE ROW LEVEL SECURITY;


--
-- Name: rrhh_turnos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.rrhh_turnos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: rrhh_turnos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.rrhh_turnos_id_seq OWNED BY public.rrhh_turnos.id;


--
-- Name: security_audit_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.security_audit_events (
    id bigint NOT NULL,
    event_uuid uuid NOT NULL,
    tenant_id bigint,
    user_id bigint,
    event character varying(80) NOT NULL,
    resource character varying(255),
    resource_id bigint,
    metadata jsonb,
    ip_address character varying(45),
    user_agent text,
    request_id uuid,
    previous_hash character varying(64),
    hash character varying(64) NOT NULL,
    created_at timestamp(0) with time zone,
    updated_at timestamp(0) with time zone
);

ALTER TABLE ONLY public.security_audit_events FORCE ROW LEVEL SECURITY;


--
-- Name: security_audit_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.security_audit_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: security_audit_events_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.security_audit_events_id_seq OWNED BY public.security_audit_events.id;


--
-- Name: sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sessions (
    id character varying(255) NOT NULL,
    user_id bigint,
    ip_address character varying(45),
    user_agent text,
    payload text NOT NULL,
    last_activity integer NOT NULL
);


--
-- Name: sucursales; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sucursales (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nombre character varying(255) NOT NULL,
    direccion character varying(255),
    telefono character varying(255),
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    clues character varying(15),
    responsable_sanitario character varying(150),
    cedula_responsable character varying(30)
);

ALTER TABLE ONLY public.sucursales FORCE ROW LEVEL SECURITY;


--
-- Name: sucursales_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.sucursales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: sucursales_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.sucursales_id_seq OWNED BY public.sucursales.id;


--
-- Name: suscripcion_adicionales; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.suscripcion_adicionales (
    id bigint NOT NULL,
    suscripcion_id bigint NOT NULL,
    modulo_id bigint NOT NULL,
    fecha_inicio date NOT NULL,
    fecha_fin date NOT NULL,
    precio_pactado numeric(10,2) DEFAULT '0'::numeric NOT NULL,
    estado character varying(20) DEFAULT 'activo'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: suscripcion_adicionales_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.suscripcion_adicionales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: suscripcion_adicionales_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.suscripcion_adicionales_id_seq OWNED BY public.suscripcion_adicionales.id;


--
-- Name: suscripcion_eventos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.suscripcion_eventos (
    id bigint NOT NULL,
    suscripcion_id bigint NOT NULL,
    accion character varying(30) NOT NULL,
    valores_anteriores jsonb,
    valores_nuevos jsonb,
    motivo text NOT NULL,
    realizado_por bigint,
    ip character varying(45),
    created_at timestamp(0) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: suscripcion_eventos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.suscripcion_eventos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: suscripcion_eventos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.suscripcion_eventos_id_seq OWNED BY public.suscripcion_eventos.id;


--
-- Name: suscripciones; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.suscripciones (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    plan_id bigint NOT NULL,
    estado character varying(20) DEFAULT 'activa'::character varying NOT NULL,
    ciclo character varying(20) DEFAULT 'mensual'::character varying NOT NULL,
    fecha_inicio date NOT NULL,
    fecha_fin date NOT NULL,
    renovacion_automatica boolean DEFAULT false NOT NULL,
    precio_lista numeric(10,2) DEFAULT '0'::numeric NOT NULL,
    descuento numeric(10,2) DEFAULT '0'::numeric NOT NULL,
    precio_pactado numeric(10,2) DEFAULT '0'::numeric NOT NULL,
    moneda character varying(3) DEFAULT 'MXN'::character varying NOT NULL,
    estado_pago character varying(20) DEFAULT 'pagado'::character varying NOT NULL,
    referencia_pago_externa character varying(120),
    notas text,
    creada_por bigint,
    cancelada_en timestamp(0) without time zone,
    motivo_cancelacion text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.suscripciones FORCE ROW LEVEL SECURITY;


--
-- Name: suscripciones_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.suscripciones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: suscripciones_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.suscripciones_id_seq OWNED BY public.suscripciones.id;


--
-- Name: tenant_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tenant_settings (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    sucursal_id bigint,
    "group" character varying(255) DEFAULT 'general'::character varying NOT NULL,
    key character varying(255) NOT NULL,
    value text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.tenant_settings FORCE ROW LEVEL SECURITY;


--
-- Name: COLUMN tenant_settings."group"; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.tenant_settings."group" IS 'Grupo de configuración, ej: general, impresion, apariencia';


--
-- Name: tenant_settings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.tenant_settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: tenant_settings_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.tenant_settings_id_seq OWNED BY public.tenant_settings.id;


--
-- Name: tenants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tenants (
    id bigint NOT NULL,
    name character varying(255) NOT NULL,
    rfc character varying(13),
    direccion character varying(255),
    phone character varying(255),
    email character varying(255) NOT NULL,
    logotipo character varying(255),
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    plan_id bigint,
    hexafact_tenant_id character varying(255),
    hexafact_sync_status character varying(24) DEFAULT 'pendiente'::character varying NOT NULL,
    hexafact_last_error text,
    hexafact_synced_at timestamp(0) with time zone,
    estado character varying(50) DEFAULT 'activo'::character varying NOT NULL,
    deshabilitado_en timestamp(0) without time zone,
    fecha_limite_purga timestamp(0) without time zone,
    motivo_deshabilitacion character varying(255),
    backup_realizado_en timestamp(0) without time zone,
    purga_ejecutada_en timestamp(0) without time zone
);


--
-- Name: tenants_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.tenants_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: tenants_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.tenants_id_seq OWNED BY public.tenants.id;


--
-- Name: urgencias_episodios; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.urgencias_episodios (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    atendido_por bigint,
    prioridad character varying(20) DEFAULT 'verde'::character varying NOT NULL,
    estado character varying(25) DEFAULT 'triage'::character varying NOT NULL,
    motivo text NOT NULL,
    signos_vitales jsonb,
    disposicion text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY public.urgencias_episodios FORCE ROW LEVEL SECURITY;


--
-- Name: urgencias_episodios_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.urgencias_episodios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: urgencias_episodios_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.urgencias_episodios_id_seq OWNED BY public.urgencias_episodios.id;


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id bigint NOT NULL,
    name character varying(255) NOT NULL,
    email character varying(255) NOT NULL,
    email_verified_at timestamp(0) without time zone,
    password character varying(255) NOT NULL,
    remember_token character varying(100),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    tenant_id bigint,
    sucursal_id bigint,
    mfa_enabled boolean DEFAULT false NOT NULL,
    mfa_secret text,
    mfa_confirmed_at timestamp(0) with time zone,
    password_change_required boolean DEFAULT false NOT NULL
);

ALTER TABLE ONLY public.users FORCE ROW LEVEL SECURITY;


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- Name: agenda_asistentes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.agenda_asistentes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    asistente_id bigint NOT NULL,
    medico_id bigint NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.agenda_asistentes FORCE ROW LEVEL SECURITY;


--
-- Name: agenda_asistentes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.agenda_asistentes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: agenda_asistentes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.agenda_asistentes_id_seq OWNED BY salud.agenda_asistentes.id;


--
-- Name: agenda_citas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.agenda_citas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint,
    profesional_id bigint NOT NULL,
    solicitada_por bigint NOT NULL,
    interconsulta_id bigint,
    tipo character varying(30) DEFAULT 'consulta'::character varying NOT NULL,
    estado character varying(20) DEFAULT 'solicitada'::character varying NOT NULL,
    inicia_en timestamp(0) without time zone NOT NULL,
    termina_en timestamp(0) without time zone NOT NULL,
    motivo text,
    cancelacion_motivo text,
    confirmada_en timestamp(0) without time zone,
    cancelada_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    consultorio_id bigint,
    llegada_en timestamp(0) without time zone,
    prospecto_nombre character varying(150),
    prospecto_telefono character varying(30),
    prospecto_email character varying(150)
);

ALTER TABLE ONLY salud.agenda_citas FORCE ROW LEVEL SECURITY;


--
-- Name: agenda_citas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.agenda_citas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: agenda_citas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.agenda_citas_id_seq OWNED BY salud.agenda_citas.id;


--
-- Name: agenda_disponibilidades; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.agenda_disponibilidades (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    profesional_id bigint NOT NULL,
    dia_semana smallint NOT NULL,
    hora_inicio time(0) without time zone NOT NULL,
    hora_fin time(0) without time zone NOT NULL,
    duracion_minutos smallint DEFAULT '30'::smallint NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    consultorio_id bigint
);

ALTER TABLE ONLY salud.agenda_disponibilidades FORCE ROW LEVEL SECURITY;


--
-- Name: agenda_disponibilidades_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.agenda_disponibilidades_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: agenda_disponibilidades_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.agenda_disponibilidades_id_seq OWNED BY salud.agenda_disponibilidades.id;


--
-- Name: antecedentes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.antecedentes (
    id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    ahf text,
    app text,
    apnp text,
    ago text,
    alergias text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: COLUMN antecedentes.ahf; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.antecedentes.ahf IS 'Antecedentes Heredofamiliares cifrados';


--
-- Name: COLUMN antecedentes.app; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.antecedentes.app IS 'Antecedentes Personales Patológicos cifrados';


--
-- Name: COLUMN antecedentes.apnp; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.antecedentes.apnp IS 'Antecedentes Personales No Patológicos cifrados';


--
-- Name: COLUMN antecedentes.ago; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.antecedentes.ago IS 'Antecedentes Gineco-Obstétricos cifrados';


--
-- Name: COLUMN antecedentes.alergias; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.antecedentes.alergias IS 'Alergias estructuradas cifradas';


--
-- Name: antecedentes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.antecedentes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: antecedentes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.antecedentes_id_seq OWNED BY salud.antecedentes.id;


--
-- Name: autorizaciones; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.autorizaciones (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    tipo character varying(20) NOT NULL,
    documento_tipo character varying(20) NOT NULL,
    documento_id bigint NOT NULL,
    documento_folio character varying(40) NOT NULL,
    solicitada_por bigint NOT NULL,
    motivo character varying(500) NOT NULL,
    importe numeric(12,2) NOT NULL,
    huella character varying(64) NOT NULL,
    estado character varying(15) DEFAULT 'pendiente'::character varying NOT NULL,
    autoaprobada boolean DEFAULT false NOT NULL,
    resuelta_por bigint,
    resuelta_en timestamp(0) without time zone,
    motivo_resolucion character varying(500),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT autorizaciones_documento_check CHECK (((documento_tipo)::text = ANY ((ARRAY['pos_venta'::character varying, 'cotizacion'::character varying])::text[]))),
    CONSTRAINT autorizaciones_estado_check CHECK (((estado)::text = ANY ((ARRAY['pendiente'::character varying, 'aprobada'::character varying, 'rechazada'::character varying, 'invalidada'::character varying])::text[]))),
    CONSTRAINT autorizaciones_tipo_check CHECK (((tipo)::text = ANY ((ARRAY['descuento'::character varying, 'cortesia'::character varying, 'cancelacion'::character varying, 'respetar_precio'::character varying])::text[])))
);

ALTER TABLE ONLY salud.autorizaciones FORCE ROW LEVEL SECURITY;


--
-- Name: autorizaciones_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.autorizaciones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: autorizaciones_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.autorizaciones_id_seq OWNED BY salud.autorizaciones.id;


--
-- Name: certificados_profesionales; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.certificados_profesionales (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    fingerprint character varying(64) NOT NULL,
    certificate text NOT NULL,
    private_key_envelope text,
    disabled_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.certificados_profesionales FORCE ROW LEVEL SECURITY;


--
-- Name: certificados_profesionales_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.certificados_profesionales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: certificados_profesionales_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.certificados_profesionales_id_seq OWNED BY salud.certificados_profesionales.id;


--
-- Name: checador_correcciones; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.checador_correcciones (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    marcaje_id bigint,
    solicitado_por bigint NOT NULL,
    aprobado_por bigint,
    tipo_correccion character varying(40) NOT NULL,
    fecha_jornada date NOT NULL,
    hora_solicitada timestamp(0) with time zone,
    motivo text NOT NULL,
    estado character varying(20) DEFAULT 'pendiente'::character varying NOT NULL,
    resolucion_nota text,
    aprobado_at timestamp(0) with time zone,
    evidencia_url character varying(255),
    created_at timestamp(0) with time zone,
    updated_at timestamp(0) with time zone
);

ALTER TABLE ONLY salud.checador_correcciones FORCE ROW LEVEL SECURITY;


--
-- Name: checador_correcciones_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.checador_correcciones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: checador_correcciones_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.checador_correcciones_id_seq OWNED BY salud.checador_correcciones.id;


--
-- Name: checador_dispositivos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.checador_dispositivos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    sucursal_id bigint,
    uuid character varying(36) NOT NULL,
    nombre character varying(120) NOT NULL,
    tipo_dispositivo character varying(30) NOT NULL,
    hmac_token character varying(64),
    activo boolean DEFAULT true NOT NULL,
    version_agente character varying(30),
    ultimo_latido_at timestamp(0) with time zone,
    metadatos jsonb,
    created_at timestamp(0) with time zone,
    updated_at timestamp(0) with time zone
);

ALTER TABLE ONLY salud.checador_dispositivos FORCE ROW LEVEL SECURITY;


--
-- Name: checador_dispositivos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.checador_dispositivos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: checador_dispositivos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.checador_dispositivos_id_seq OWNED BY salud.checador_dispositivos.id;


--
-- Name: checador_horas_extra; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.checador_horas_extra (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    autorizado_por bigint,
    fecha date NOT NULL,
    horas_solicitadas numeric(5,2) NOT NULL,
    horas_autorizadas numeric(5,2) DEFAULT '0'::numeric NOT NULL,
    motivo text NOT NULL,
    estado character varying(25) DEFAULT 'pendiente'::character varying NOT NULL,
    corrida_id bigint,
    created_at timestamp(0) with time zone,
    updated_at timestamp(0) with time zone
);

ALTER TABLE ONLY salud.checador_horas_extra FORCE ROW LEVEL SECURITY;


--
-- Name: checador_horas_extra_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.checador_horas_extra_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: checador_horas_extra_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.checador_horas_extra_id_seq OWNED BY salud.checador_horas_extra.id;


--
-- Name: checador_marcajes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.checador_marcajes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint NOT NULL,
    dispositivo_id bigint,
    canal character varying(20) NOT NULL,
    tipo_evento character varying(30) NOT NULL,
    ocurrido_en timestamp(0) with time zone NOT NULL,
    recibido_en timestamp(0) with time zone NOT NULL,
    zona_horaria character varying(50) DEFAULT 'America/Mexico_City'::character varying NOT NULL,
    deriva_segundos integer DEFAULT 0 NOT NULL,
    operacion_id character varying(36) NOT NULL,
    secuencia_dispositivo integer,
    evidencia_metadatos jsonb,
    hash_anterior character varying(64),
    marcaje_hash character varying(64) NOT NULL,
    created_at timestamp(0) with time zone,
    updated_at timestamp(0) with time zone
);

ALTER TABLE ONLY salud.checador_marcajes FORCE ROW LEVEL SECURITY;


--
-- Name: checador_marcajes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.checador_marcajes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: checador_marcajes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.checador_marcajes_id_seq OWNED BY salud.checador_marcajes.id;


--
-- Name: cie10_catalog; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.cie10_catalog (
    id bigint NOT NULL,
    clave character varying(10) NOT NULL,
    descripcion character varying(255) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    sexo_permitido character varying(5),
    edad_minima character varying(15),
    edad_maxima character varying(15),
    vigente boolean DEFAULT true NOT NULL
);


--
-- Name: cie10_catalog_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.cie10_catalog_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cie10_catalog_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.cie10_catalog_id_seq OWNED BY salud.cie10_catalog.id;


--
-- Name: citas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.citas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    medico_id bigint NOT NULL,
    fecha_hora timestamp(0) without time zone NOT NULL,
    duracion_minutos integer DEFAULT 30 NOT NULL,
    estado character varying(255) DEFAULT 'Programada'::character varying NOT NULL,
    tipo character varying(255) DEFAULT 'Presencial'::character varying NOT NULL,
    motivo text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone,
    CONSTRAINT citas_estado_check CHECK (((estado)::text = ANY ((ARRAY['Programada'::character varying, 'Confirmada'::character varying, 'En Curso'::character varying, 'Completada'::character varying, 'Cancelada'::character varying, 'No Asistio'::character varying])::text[]))),
    CONSTRAINT citas_tipo_check CHECK (((tipo)::text = ANY ((ARRAY['Presencial'::character varying, 'Telemedicina'::character varying, 'Domicilio'::character varying])::text[])))
);

ALTER TABLE ONLY salud.citas FORCE ROW LEVEL SECURITY;


--
-- Name: citas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.citas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: citas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.citas_id_seq OWNED BY salud.citas.id;


--
-- Name: clinic_connections; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.clinic_connections (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    provider character varying(20) NOT NULL,
    credentials text NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.clinic_connections FORCE ROW LEVEL SECURITY;


--
-- Name: clinic_messages; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.clinic_messages (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    connection_id uuid NOT NULL,
    consent_id uuid NOT NULL,
    user_id bigint NOT NULL,
    appointment_id bigint,
    appointment_start timestamp(0) without time zone,
    template character varying(100) NOT NULL,
    category character varying(20) NOT NULL,
    deduplication_key character varying(64) NOT NULL,
    state character varying(24) DEFAULT 'pending'::character varying NOT NULL,
    attempts smallint DEFAULT '0'::smallint NOT NULL,
    due_at timestamp(0) without time zone NOT NULL,
    remote_id character varying(255),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.clinic_messages FORCE ROW LEVEL SECURITY;


--
-- Name: clinic_print_jobs; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.clinic_print_jobs (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    sucursal_id bigint NOT NULL,
    user_id bigint NOT NULL,
    document_id uuid NOT NULL,
    printer_id uuid,
    agent_id uuid,
    state character varying(24) DEFAULT 'waiting'::character varying NOT NULL,
    lease_token character varying(64),
    lease_expires_at timestamp(0) without time zone,
    generation integer DEFAULT 0 NOT NULL,
    attempts smallint DEFAULT '0'::smallint NOT NULL,
    next_attempt_at timestamp(0) without time zone,
    expires_at timestamp(0) without time zone NOT NULL,
    reason character varying(200),
    confirmation character varying(30),
    remote_job_id integer,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.clinic_print_jobs FORCE ROW LEVEL SECURITY;


--
-- Name: clinic_printers; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.clinic_printers (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    sucursal_id bigint NOT NULL,
    name character varying(100) NOT NULL,
    paused boolean DEFAULT false NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.clinic_printers FORCE ROW LEVEL SECURITY;


--
-- Name: clinical_archives; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.clinical_archives (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    archive_id uuid NOT NULL,
    part integer NOT NULL,
    total_parts integer NOT NULL,
    author_device_id uuid NOT NULL,
    envelope text NOT NULL,
    envelope_hash character varying(64) NOT NULL,
    created_at timestamp(0) without time zone NOT NULL,
    CONSTRAINT archive_part_range CHECK (((part >= 0) AND (part < total_parts) AND ((total_parts >= 2) AND (total_parts <= 4096))))
);

ALTER TABLE ONLY salud.clinical_archives FORCE ROW LEVEL SECURITY;


--
-- Name: cobros; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.cobros (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint,
    profesional_id bigint,
    agenda_cita_id bigint,
    concepto character varying(20) NOT NULL,
    descripcion character varying(255),
    monto numeric(12,2) NOT NULL,
    metodo character varying(20) NOT NULL,
    plazo_meses smallint DEFAULT '1'::smallint NOT NULL,
    porcentaje_comision_bancaria numeric(5,2) NOT NULL,
    comision_bancaria numeric(12,2) NOT NULL,
    monto_neto numeric(12,2) NOT NULL,
    esquema_pago character varying(20) NOT NULL,
    porcentaje_honorario numeric(5,2) NOT NULL,
    honorario_medico numeric(12,2) NOT NULL,
    estado character varying(20) DEFAULT 'pagado'::character varying NOT NULL,
    motivo_cancelacion character varying(255),
    cancelado_por bigint,
    cancelado_en timestamp(0) without time zone,
    cobrado_por bigint NOT NULL,
    cobrado_en timestamp(0) without time zone NOT NULL,
    liquidacion_id bigint,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    comision_bancaria_base numeric(12,2),
    iva_comision_bancaria numeric(12,2),
    CONSTRAINT cobros_concepto CHECK (((concepto)::text = ANY ((ARRAY['consulta'::character varying, 'tratamiento'::character varying, 'procedimiento'::character varying, 'otro'::character varying, 'venta_articulos'::character varying])::text[]))),
    CONSTRAINT cobros_esquema CHECK (((esquema_pago)::text = ANY ((ARRAY['nomina_fija'::character varying, 'colaboracion'::character varying])::text[]))),
    CONSTRAINT cobros_estado CHECK (((estado)::text = ANY ((ARRAY['pagado'::character varying, 'cancelado'::character varying])::text[]))),
    CONSTRAINT cobros_iva_cuadra CHECK ((((comision_bancaria_base IS NULL) AND (iva_comision_bancaria IS NULL)) OR ((comision_bancaria_base IS NOT NULL) AND (iva_comision_bancaria IS NOT NULL) AND (comision_bancaria_base >= (0)::numeric) AND (iva_comision_bancaria >= (0)::numeric) AND ((comision_bancaria_base + iva_comision_bancaria) = comision_bancaria)))),
    CONSTRAINT cobros_liquidado_no_cancelado CHECK ((NOT (((estado)::text = 'cancelado'::text) AND (liquidacion_id IS NOT NULL)))),
    CONSTRAINT cobros_metodo CHECK (((metodo)::text = ANY ((ARRAY['efectivo'::character varying, 'tarjeta_debito'::character varying, 'tarjeta_credito'::character varying, 'transferencia'::character varying])::text[]))),
    CONSTRAINT cobros_monto_positivo CHECK (((monto > (0)::numeric) AND (comision_bancaria >= (0)::numeric) AND (monto_neto >= (0)::numeric) AND (honorario_medico >= (0)::numeric))),
    CONSTRAINT cobros_partes_check CHECK ((((concepto)::text = 'venta_articulos'::text) OR ((paciente_id IS NOT NULL) AND (profesional_id IS NOT NULL)))),
    CONSTRAINT cobros_plazo CHECK ((((plazo_meses >= 1) AND (plazo_meses <= 48)) AND ((plazo_meses = 1) OR ((metodo)::text = 'tarjeta_credito'::text)))),
    CONSTRAINT cobros_porcentajes CHECK ((((porcentaje_comision_bancaria >= (0)::numeric) AND (porcentaje_comision_bancaria <= (100)::numeric)) AND ((porcentaje_honorario >= (0)::numeric) AND (porcentaje_honorario <= (100)::numeric)))),
    CONSTRAINT cobros_venta_sin_honorario_check CHECK ((((concepto)::text <> 'venta_articulos'::text) OR ((profesional_id IS NULL) AND (honorario_medico = (0)::numeric))))
);

ALTER TABLE ONLY salud.cobros FORCE ROW LEVEL SECURITY;


--
-- Name: cobros_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.cobros_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cobros_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.cobros_id_seq OWNED BY salud.cobros.id;


--
-- Name: comisiones_bancarias; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.comisiones_bancarias (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    metodo character varying(20) NOT NULL,
    plazo_meses smallint DEFAULT '1'::smallint NOT NULL,
    porcentaje numeric(5,2) NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    incluye_iva boolean DEFAULT true NOT NULL,
    porcentaje_iva numeric(5,2) DEFAULT '16'::numeric NOT NULL,
    cuota_fija numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    fuente_url character varying(2048),
    fecha_consulta date,
    CONSTRAINT comisiones_iva_valido CHECK ((((porcentaje_iva >= (0)::numeric) AND (porcentaje_iva <= (100)::numeric)) AND (cuota_fija >= (0)::numeric))),
    CONSTRAINT comisiones_metodo CHECK (((metodo)::text = ANY ((ARRAY['efectivo'::character varying, 'tarjeta_debito'::character varying, 'tarjeta_credito'::character varying, 'transferencia'::character varying])::text[]))),
    CONSTRAINT comisiones_plazo CHECK ((((plazo_meses >= 1) AND (plazo_meses <= 48)) AND ((plazo_meses = 1) OR ((metodo)::text = 'tarjeta_credito'::text)))),
    CONSTRAINT comisiones_porcentaje_rango CHECK (((porcentaje >= (0)::numeric) AND (porcentaje <= (100)::numeric)))
);

ALTER TABLE ONLY salud.comisiones_bancarias FORCE ROW LEVEL SECURITY;


--
-- Name: comisiones_bancarias_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.comisiones_bancarias_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: comisiones_bancarias_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.comisiones_bancarias_id_seq OWNED BY salud.comisiones_bancarias.id;


--
-- Name: compras_orden_items; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.compras_orden_items (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    orden_id bigint NOT NULL,
    medicamento_id bigint,
    descripcion character varying(200) NOT NULL,
    cantidad_solicitada numeric(10,2) NOT NULL,
    cantidad_recibida numeric(10,2) DEFAULT '0'::numeric NOT NULL,
    costo_unitario numeric(12,2) NOT NULL,
    subtotal numeric(12,2) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.compras_orden_items FORCE ROW LEVEL SECURITY;


--
-- Name: compras_orden_items_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.compras_orden_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: compras_orden_items_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.compras_orden_items_id_seq OWNED BY salud.compras_orden_items.id;


--
-- Name: compras_ordenes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.compras_ordenes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    folio character varying(40) NOT NULL,
    proveedor_id bigint NOT NULL,
    almacen_id bigint NOT NULL,
    creado_por bigint NOT NULL,
    autorizado_por bigint,
    estado character varying(30) DEFAULT 'borrador'::character varying NOT NULL,
    fecha_emision date NOT NULL,
    fecha_esperada date,
    subtotal numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    iva numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    total numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    notas text,
    autorizada_en timestamp(0) without time zone,
    recibida_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.compras_ordenes FORCE ROW LEVEL SECURITY;


--
-- Name: compras_ordenes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.compras_ordenes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: compras_ordenes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.compras_ordenes_id_seq OWNED BY salud.compras_ordenes.id;


--
-- Name: compras_proveedores; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.compras_proveedores (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    razon_social character varying(200) NOT NULL,
    nombre_comercial character varying(150),
    rfc character varying(20),
    contacto_nombre character varying(120),
    telefono character varying(30),
    email character varying(120),
    dias_credito smallint DEFAULT '0'::smallint NOT NULL,
    limite_credito numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    banco character varying(80),
    clabe character varying(25),
    notas text,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.compras_proveedores FORCE ROW LEVEL SECURITY;


--
-- Name: compras_proveedores_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.compras_proveedores_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: compras_proveedores_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.compras_proveedores_id_seq OWNED BY salud.compras_proveedores.id;


--
-- Name: compras_usuario_almacenes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.compras_usuario_almacenes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    almacen_id bigint NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.compras_usuario_almacenes FORCE ROW LEVEL SECURITY;


--
-- Name: compras_usuario_almacenes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.compras_usuario_almacenes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: compras_usuario_almacenes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.compras_usuario_almacenes_id_seq OWNED BY salud.compras_usuario_almacenes.id;


--
-- Name: consentimientos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.consentimientos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    encuentro_id bigint,
    tipo character varying(60) NOT NULL,
    contenido text NOT NULL,
    estado character varying(20) DEFAULT 'borrador'::character varying NOT NULL,
    firmado_por bigint,
    firmado_en timestamp(0) without time zone,
    firma_hash character varying(64),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.consentimientos FORCE ROW LEVEL SECURITY;


--
-- Name: consentimientos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.consentimientos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: consentimientos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.consentimientos_id_seq OWNED BY salud.consentimientos.id;


--
-- Name: consultas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.consultas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    medico_id bigint NOT NULL,
    cita_id bigint,
    motivo_consulta text,
    exploracion_fisica text,
    signos_vitales json,
    evolucion_padecimiento text,
    plan_estudio_tratamiento text,
    pronostico text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.consultas FORCE ROW LEVEL SECURITY;


--
-- Name: consultas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.consultas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: consultas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.consultas_id_seq OWNED BY salud.consultas.id;


--
-- Name: consultorios; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.consultorios (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    sucursal_id bigint,
    nombre character varying(120) NOT NULL,
    codigo character varying(30) NOT NULL,
    especialidad character varying(120),
    ubicacion character varying(120),
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    tipo character varying(50) DEFAULT 'consultorio'::character varying NOT NULL
);

ALTER TABLE ONLY salud.consultorios FORCE ROW LEVEL SECURITY;


--
-- Name: consultorios_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.consultorios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: consultorios_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.consultorios_id_seq OWNED BY salud.consultorios.id;


--
-- Name: cotizacion_pagos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.cotizacion_pagos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    cotizacion_id bigint NOT NULL,
    numero smallint NOT NULL,
    tipo character varying(12) NOT NULL,
    fecha_programada date NOT NULL,
    monto numeric(12,2) NOT NULL,
    metodo character varying(20),
    plazo_meses smallint DEFAULT '1'::smallint NOT NULL,
    estado character varying(10) DEFAULT 'pendiente'::character varying NOT NULL,
    cobro_id bigint,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT cotizacion_pagos_check CHECK ((((tipo)::text = ANY ((ARRAY['anticipo'::character varying, 'parcialidad'::character varying])::text[])) AND ((estado)::text = ANY ((ARRAY['pendiente'::character varying, 'pagado'::character varying, 'vencido'::character varying])::text[])) AND (monto > (0)::numeric)))
);

ALTER TABLE ONLY salud.cotizacion_pagos FORCE ROW LEVEL SECURITY;


--
-- Name: cotizacion_pagos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.cotizacion_pagos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cotizacion_pagos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.cotizacion_pagos_id_seq OWNED BY salud.cotizacion_pagos.id;


--
-- Name: cotizacion_partidas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.cotizacion_partidas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    cotizacion_id bigint NOT NULL,
    tipo character varying(10) NOT NULL,
    servicio_id bigint,
    paquete_id bigint,
    medicamento_id bigint,
    articulo_general_id bigint,
    descripcion character varying(255) NOT NULL,
    cantidad integer NOT NULL,
    sesiones smallint DEFAULT '1'::smallint NOT NULL,
    precio_lista numeric(12,2) NOT NULL,
    descuento jsonb,
    cortesia boolean DEFAULT false NOT NULL,
    politica boolean DEFAULT false NOT NULL,
    motivo character varying(500),
    tasa_iva numeric(5,4) NOT NULL,
    descuento_monto numeric(12,2) NOT NULL,
    iva numeric(12,2) NOT NULL,
    importe numeric(12,2) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT cotizacion_partidas_tipo_check CHECK (((tipo)::text = ANY ((ARRAY['servicio'::character varying, 'paquete'::character varying, 'salud'::character varying, 'general'::character varying])::text[])))
);

ALTER TABLE ONLY salud.cotizacion_partidas FORCE ROW LEVEL SECURITY;


--
-- Name: cotizacion_partidas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.cotizacion_partidas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cotizacion_partidas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.cotizacion_partidas_id_seq OWNED BY salud.cotizacion_partidas.id;


--
-- Name: cotizaciones; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.cotizaciones (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    folio character varying(40) NOT NULL,
    paciente_id bigint,
    prospecto_nombre character varying(255),
    prospecto_telefono character varying(30),
    sucursal_id bigint,
    elaborada_por bigint NOT NULL,
    fecha_inicio date NOT NULL,
    vigente_hasta date NOT NULL,
    notas text,
    descuento_general jsonb,
    cortesia_general boolean DEFAULT false NOT NULL,
    motivo_descuento character varying(500),
    primera_visita boolean DEFAULT false NOT NULL,
    subtotal numeric(12,2) NOT NULL,
    descuento numeric(12,2) NOT NULL,
    iva numeric(12,2) NOT NULL,
    total numeric(12,2) NOT NULL,
    huella character varying(64) NOT NULL,
    estado character varying(25) DEFAULT 'borrador'::character varying NOT NULL,
    aceptada_en timestamp(0) without time zone,
    convertida_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT cotizaciones_destinatario_check CHECK (((paciente_id IS NOT NULL) OR (prospecto_nombre IS NOT NULL))),
    CONSTRAINT cotizaciones_estado_check CHECK (((estado)::text = ANY ((ARRAY['borrador'::character varying, 'pendiente_autorizacion'::character varying, 'autorizada'::character varying, 'aceptada'::character varying, 'convertida'::character varying, 'rechazada'::character varying, 'vencida'::character varying, 'cancelada'::character varying])::text[])))
);

ALTER TABLE ONLY salud.cotizaciones FORCE ROW LEVEL SECURITY;


--
-- Name: cotizaciones_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.cotizaciones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cotizaciones_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.cotizaciones_id_seq OWNED BY salud.cotizaciones.id;


--
-- Name: dgis_lotes_exportacion; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.dgis_lotes_exportacion (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    sucursal_id bigint,
    generado_por bigint NOT NULL,
    folio character varying(40) NOT NULL,
    guia_tipo character varying(40) NOT NULL,
    formato character varying(20) NOT NULL,
    periodo_inicio date NOT NULL,
    periodo_fin date NOT NULL,
    total_registros integer DEFAULT 0 NOT NULL,
    archivo_nombre character varying(150) NOT NULL,
    archivo_sha256 character varying(64) NOT NULL,
    contenido text NOT NULL,
    estado character varying(30) DEFAULT 'generado'::character varying NOT NULL,
    descargado_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.dgis_lotes_exportacion FORCE ROW LEVEL SECURITY;


--
-- Name: dgis_lotes_exportacion_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.dgis_lotes_exportacion_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: dgis_lotes_exportacion_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.dgis_lotes_exportacion_id_seq OWNED BY salud.dgis_lotes_exportacion.id;


--
-- Name: diagnosticos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.diagnosticos (
    id bigint NOT NULL,
    consulta_id bigint NOT NULL,
    cie10_id bigint,
    diagnostico_texto character varying(255),
    tipo character varying(255) DEFAULT 'Presuntivo'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone,
    CONSTRAINT diagnosticos_tipo_check CHECK (((tipo)::text = ANY ((ARRAY['Presuntivo'::character varying, 'Definitivo'::character varying])::text[])))
);


--
-- Name: diagnosticos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.diagnosticos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: diagnosticos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.diagnosticos_id_seq OWNED BY salud.diagnosticos.id;


--
-- Name: documentos_intercambio; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.documentos_intercambio (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    user_id bigint NOT NULL,
    document_hash character varying(64) NOT NULL,
    evidence text NOT NULL,
    created_at timestamp(0) without time zone NOT NULL
);

ALTER TABLE ONLY salud.documentos_intercambio FORCE ROW LEVEL SECURITY;


--
-- Name: documentos_intercambio_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.documentos_intercambio_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: documentos_intercambio_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.documentos_intercambio_id_seq OWNED BY salud.documentos_intercambio.id;


--
-- Name: ece_audit_logs; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.ece_audit_logs (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint,
    action character varying(255) NOT NULL,
    table_name character varying(255) NOT NULL,
    record_id bigint NOT NULL,
    old_values json,
    new_values json,
    ip_address character varying(45),
    user_agent character varying(255),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    event_uuid uuid,
    request_id uuid,
    previous_hash character varying(64),
    hash character varying(64)
);

ALTER TABLE ONLY salud.ece_audit_logs FORCE ROW LEVEL SECURITY;


--
-- Name: ece_audit_logs_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.ece_audit_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: ece_audit_logs_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.ece_audit_logs_id_seq OWNED BY salud.ece_audit_logs.id;


--
-- Name: edge_devices; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.edge_devices (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    public_keys text NOT NULL,
    fingerprint character varying(64) NOT NULL,
    approved_at timestamp(0) without time zone,
    revoked_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.edge_devices FORCE ROW LEVEL SECURITY;


--
-- Name: edge_documents; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.edge_documents (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    author_device_id uuid NOT NULL,
    envelope text NOT NULL,
    envelope_hash character varying(64) NOT NULL,
    created_at timestamp(0) without time zone NOT NULL
);

ALTER TABLE ONLY salud.edge_documents FORCE ROW LEVEL SECURITY;


--
-- Name: encuentros_clinicos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.encuentros_clinicos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    profesional_id bigint NOT NULL,
    cita_id bigint,
    tipo character varying(40) NOT NULL,
    estado character varying(20) DEFAULT 'borrador'::character varying NOT NULL,
    iniciado_en timestamp(0) without time zone NOT NULL,
    firmado_en timestamp(0) without time zone,
    firmado_por bigint,
    firma_hash character varying(64),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    agenda_cita_id bigint
);

ALTER TABLE ONLY salud.encuentros_clinicos FORCE ROW LEVEL SECURITY;


--
-- Name: encuentros_clinicos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.encuentros_clinicos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: encuentros_clinicos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.encuentros_clinicos_id_seq OWNED BY salud.encuentros_clinicos.id;


--
-- Name: enfermeros; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.enfermeros (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint,
    cedula_profesional character varying(255),
    turno character varying(50),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.enfermeros FORCE ROW LEVEL SECURITY;


--
-- Name: enfermeros_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.enfermeros_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: enfermeros_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.enfermeros_id_seq OWNED BY salud.enfermeros.id;


--
-- Name: enmiendas_clinicas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.enmiendas_clinicas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nota_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    autor_id bigint NOT NULL,
    motivo text NOT NULL,
    contenido text NOT NULL,
    enmienda_hash character varying(64) NOT NULL,
    creada_en timestamp(0) without time zone NOT NULL
);

ALTER TABLE ONLY salud.enmiendas_clinicas FORCE ROW LEVEL SECURITY;


--
-- Name: enmiendas_clinicas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.enmiendas_clinicas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: enmiendas_clinicas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.enmiendas_clinicas_id_seq OWNED BY salud.enmiendas_clinicas.id;


--
-- Name: espacio_tipos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.espacio_tipos (
    id bigint NOT NULL,
    tenant_id bigint,
    clave character varying(50) NOT NULL,
    nombre character varying(100) NOT NULL,
    descripcion character varying(255),
    es_sistema boolean DEFAULT false NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.espacio_tipos FORCE ROW LEVEL SECURITY;


--
-- Name: espacio_tipos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.espacio_tipos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: espacio_tipos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.espacio_tipos_id_seq OWNED BY salud.espacio_tipos.id;


--
-- Name: especialidad_guia_dgis; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.especialidad_guia_dgis (
    id bigint NOT NULL,
    tenant_id bigint,
    especialidad_id bigint NOT NULL,
    guia_tipo character varying(24) NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.especialidad_guia_dgis FORCE ROW LEVEL SECURITY;


--
-- Name: especialidad_guia_dgis_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.especialidad_guia_dgis_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: especialidad_guia_dgis_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.especialidad_guia_dgis_id_seq OWNED BY salud.especialidad_guia_dgis.id;


--
-- Name: especialidades_medicas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.especialidades_medicas (
    id bigint NOT NULL,
    tenant_id bigint,
    clave character varying(60) NOT NULL,
    nombre character varying(120) NOT NULL,
    descripcion character varying(255),
    es_sistema boolean DEFAULT false NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.especialidades_medicas FORCE ROW LEVEL SECURITY;


--
-- Name: especialidades_medicas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.especialidades_medicas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: especialidades_medicas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.especialidades_medicas_id_seq OWNED BY salud.especialidades_medicas.id;


--
-- Name: evaluaciones_especializadas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.evaluaciones_especializadas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    encuentro_id bigint,
    paciente_id bigint NOT NULL,
    profesional_id bigint NOT NULL,
    sucursal_id bigint,
    guia_tipo character varying(40) NOT NULL,
    guia_version character varying(20) DEFAULT '2026.1'::character varying NOT NULL,
    clues character varying(15),
    payload jsonb NOT NULL,
    validado boolean DEFAULT false NOT NULL,
    errores_validacion jsonb,
    estado character varying(30) DEFAULT 'borrador'::character varying NOT NULL,
    firmado_en timestamp(0) without time zone,
    firma_hash character varying(64),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.evaluaciones_especializadas FORCE ROW LEVEL SECURITY;


--
-- Name: evaluaciones_especializadas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.evaluaciones_especializadas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: evaluaciones_especializadas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.evaluaciones_especializadas_id_seq OWNED BY salud.evaluaciones_especializadas.id;


--
-- Name: farmacia_almacen_tipos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.farmacia_almacen_tipos (
    id bigint NOT NULL,
    tenant_id bigint,
    clave character varying(50) NOT NULL,
    nombre character varying(100) NOT NULL,
    descripcion character varying(255),
    es_sistema boolean DEFAULT false NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    permite_compras boolean DEFAULT false NOT NULL
);

ALTER TABLE ONLY salud.farmacia_almacen_tipos FORCE ROW LEVEL SECURITY;


--
-- Name: farmacia_almacen_tipos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.farmacia_almacen_tipos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: farmacia_almacen_tipos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.farmacia_almacen_tipos_id_seq OWNED BY salud.farmacia_almacen_tipos.id;


--
-- Name: farmacia_almacenes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.farmacia_almacenes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nombre character varying(120) NOT NULL,
    codigo character varying(40) NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    tipo character varying(50) DEFAULT 'farmacia'::character varying NOT NULL,
    sucursal_id bigint,
    almacen_surtidor_id bigint,
    consultorio_id bigint,
    permite_compras boolean DEFAULT false NOT NULL,
    CONSTRAINT farmacia_almacenes_mostrador_sucursal_check CHECK ((((tipo)::text <> 'mostrador'::text) OR (sucursal_id IS NOT NULL))),
    CONSTRAINT farmacia_almacenes_surtidor_distinto_check CHECK (((almacen_surtidor_id IS NULL) OR (almacen_surtidor_id <> id)))
);

ALTER TABLE ONLY salud.farmacia_almacenes FORCE ROW LEVEL SECURITY;


--
-- Name: farmacia_almacenes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.farmacia_almacenes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: farmacia_almacenes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.farmacia_almacenes_id_seq OWNED BY salud.farmacia_almacenes.id;


--
-- Name: farmacia_movimientos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.farmacia_movimientos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    almacen_id bigint NOT NULL,
    medicamento_id bigint NOT NULL,
    lote_id bigint NOT NULL,
    paciente_id bigint,
    receta_id bigint,
    realizado_por bigint NOT NULL,
    tipo character varying(30) NOT NULL,
    cantidad integer NOT NULL,
    saldo_lote integer NOT NULL,
    motivo text,
    metadatos jsonb,
    ocurrido_en timestamp(0) without time zone NOT NULL,
    hash_anterior character varying(64),
    movimiento_hash character varying(64) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.farmacia_movimientos FORCE ROW LEVEL SECURITY;


--
-- Name: farmacia_movimientos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.farmacia_movimientos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: farmacia_movimientos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.farmacia_movimientos_id_seq OWNED BY salud.farmacia_movimientos.id;


--
-- Name: farmacia_solicitud_partidas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.farmacia_solicitud_partidas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    solicitud_id bigint NOT NULL,
    medicamento_id bigint,
    cantidad_solicitada integer NOT NULL,
    cantidad_aprobada integer,
    cantidad_surtida integer DEFAULT 0 NOT NULL,
    cantidad_recibida integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    articulo_general_id bigint,
    CONSTRAINT farmacia_partidas_cantidades_check CHECK (((cantidad_solicitada > 0) AND (cantidad_surtida <= COALESCE(cantidad_aprobada, 0)) AND (cantidad_recibida <= cantidad_surtida))),
    CONSTRAINT farmacia_partidas_un_catalogo_check CHECK (((medicamento_id IS NULL) <> (articulo_general_id IS NULL)))
);

ALTER TABLE ONLY salud.farmacia_solicitud_partidas FORCE ROW LEVEL SECURITY;


--
-- Name: farmacia_solicitud_partidas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.farmacia_solicitud_partidas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: farmacia_solicitud_partidas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.farmacia_solicitud_partidas_id_seq OWNED BY salud.farmacia_solicitud_partidas.id;


--
-- Name: farmacia_solicitudes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.farmacia_solicitudes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    folio character varying(30) NOT NULL,
    almacen_solicitante_id bigint,
    almacen_surtidor_id bigint NOT NULL,
    solicitud_origen_id bigint,
    estado character varying(20) DEFAULT 'borrador'::character varying NOT NULL,
    prioridad character varying(10) DEFAULT 'normal'::character varying NOT NULL,
    creada_por bigint,
    creada_en timestamp(0) without time zone,
    enviada_por bigint,
    enviada_en timestamp(0) without time zone,
    aprobada_por bigint,
    aprobada_en timestamp(0) without time zone,
    rechazada_por bigint,
    rechazada_en timestamp(0) without time zone,
    surtida_por bigint,
    surtida_en timestamp(0) without time zone,
    recibida_por bigint,
    recibida_en timestamp(0) without time zone,
    cancelada_por bigint,
    cancelada_en timestamp(0) without time zone,
    notas text,
    motivo_rechazo text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    canal character varying(30) DEFAULT 'entre_almacenes'::character varying NOT NULL,
    area_origen character varying(30),
    paciente_id bigint,
    consultorio_id bigint,
    urgencias_episodio_id bigint,
    hospital_admision_id bigint,
    quirofano_caso_id bigint,
    solicitante_user_id bigint,
    destino_tipo character varying(20),
    destino_id bigint,
    departamento_id bigint,
    catalogo character varying(10) DEFAULT 'salud'::character varying NOT NULL,
    grupo_folio character varying(30),
    autorizada_por bigint,
    autorizada_en timestamp(0) without time zone,
    excede_cuota boolean DEFAULT false NOT NULL,
    cierre_automatico boolean DEFAULT false NOT NULL,
    CONSTRAINT farmacia_solicitudes_almacenes_check CHECK ((almacen_solicitante_id <> almacen_surtidor_id)),
    CONSTRAINT farmacia_solicitudes_canal_check CHECK (((canal)::text = ANY ((ARRAY['entre_almacenes'::character varying, 'insumos_area'::character varying, 'medicamentos_farmacia'::character varying, 'consumo_interno'::character varying])::text[]))),
    CONSTRAINT farmacia_solicitudes_catalogo_check CHECK (((catalogo)::text = ANY ((ARRAY['salud'::character varying, 'general'::character varying])::text[]))),
    CONSTRAINT farmacia_solicitudes_consumo_check CHECK (((((canal)::text = 'consumo_interno'::text) AND (solicitante_user_id IS NOT NULL) AND ((destino_tipo)::text = ANY ((ARRAY['personal'::character varying, 'departamento'::character varying, 'consultorio'::character varying, 'sala'::character varying, 'area'::character varying])::text[]))) OR (((canal)::text <> 'consumo_interno'::text) AND (almacen_solicitante_id IS NOT NULL) AND ((catalogo)::text = 'salud'::text)))),
    CONSTRAINT farmacia_solicitudes_estado_check CHECK (((estado)::text = ANY ((ARRAY['borrador'::character varying, 'enviada'::character varying, 'autorizada'::character varying, 'aprobada'::character varying, 'surtida_parcial'::character varying, 'surtida'::character varying, 'recibida'::character varying, 'rechazada'::character varying, 'cancelada'::character varying])::text[]))),
    CONSTRAINT farmacia_solicitudes_med_context_check CHECK ((((canal)::text <> 'medicamentos_farmacia'::text) OR ((paciente_id IS NOT NULL) AND ((urgencias_episodio_id IS NOT NULL) OR (hospital_admision_id IS NOT NULL) OR (quirofano_caso_id IS NOT NULL))))),
    CONSTRAINT farmacia_solicitudes_prioridad_check CHECK (((prioridad)::text = ANY ((ARRAY['baja'::character varying, 'normal'::character varying, 'alta'::character varying, 'urgente'::character varying])::text[])))
);

ALTER TABLE ONLY salud.farmacia_solicitudes FORCE ROW LEVEL SECURITY;


--
-- Name: farmacia_solicitudes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.farmacia_solicitudes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: farmacia_solicitudes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.farmacia_solicitudes_id_seq OWNED BY salud.farmacia_solicitudes.id;


--
-- Name: firmas_avanzadas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.firmas_avanzadas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nota_id bigint NOT NULL,
    user_id bigint NOT NULL,
    certificado_id bigint NOT NULL,
    document_hash character varying(64) NOT NULL,
    evidence text NOT NULL,
    created_at timestamp(0) without time zone NOT NULL
);

ALTER TABLE ONLY salud.firmas_avanzadas FORCE ROW LEVEL SECURITY;


--
-- Name: firmas_avanzadas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.firmas_avanzadas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: firmas_avanzadas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.firmas_avanzadas_id_seq OWNED BY salud.firmas_avanzadas.id;


--
-- Name: hospital_cuidados; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.hospital_cuidados (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    admision_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    registrado_por bigint NOT NULL,
    tipo character varying(30) NOT NULL,
    descripcion text NOT NULL,
    datos jsonb,
    registrado_en timestamp(0) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.hospital_cuidados FORCE ROW LEVEL SECURITY;


--
-- Name: hospital_cuidados_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.hospital_cuidados_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: hospital_cuidados_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.hospital_cuidados_id_seq OWNED BY salud.hospital_cuidados.id;


--
-- Name: interconsultas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.interconsultas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    encuentro_id bigint,
    solicitante_id bigint NOT NULL,
    especialista_id bigint,
    cita_id bigint,
    especialidad character varying(100) NOT NULL,
    prioridad character varying(20) DEFAULT 'normal'::character varying NOT NULL,
    estado character varying(20) DEFAULT 'solicitada'::character varying NOT NULL,
    motivo text NOT NULL,
    respuesta text,
    aceptada_en timestamp(0) without time zone,
    respondida_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.interconsultas FORCE ROW LEVEL SECURITY;


--
-- Name: interconsultas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.interconsultas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: interconsultas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.interconsultas_id_seq OWNED BY salud.interconsultas.id;


--
-- Name: lab_convenios; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.lab_convenios (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    proveedor_id bigint NOT NULL,
    estudio_id bigint NOT NULL,
    codigo_externo character varying(60),
    costo_pactado numeric(12,2) NOT NULL,
    sla_horas integer DEFAULT 24 NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    vigente_desde date,
    vigente_hasta date,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.lab_convenios FORCE ROW LEVEL SECURITY;


--
-- Name: lab_convenios_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.lab_convenios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: lab_convenios_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.lab_convenios_id_seq OWNED BY salud.lab_convenios.id;


--
-- Name: lab_estudios; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.lab_estudios (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    codigo character varying(40) NOT NULL,
    nombre character varying(200) NOT NULL,
    area character varying(80) NOT NULL,
    muestra_tipo character varying(60) NOT NULL,
    tubo_recipiente character varying(80),
    preparacion text,
    modalidad character varying(20) DEFAULT 'propio'::character varying NOT NULL,
    sla_horas integer DEFAULT 24 NOT NULL,
    precio_base numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    unidades_referencia character varying(60),
    rango_referencia text,
    version integer DEFAULT 1 NOT NULL,
    vigente boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.lab_estudios FORCE ROW LEVEL SECURITY;


--
-- Name: lab_estudios_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.lab_estudios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: lab_estudios_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.lab_estudios_id_seq OWNED BY salud.lab_estudios.id;


--
-- Name: lab_muestras; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.lab_muestras (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    orden_id bigint NOT NULL,
    partida_id bigint NOT NULL,
    codigo_etiqueta character varying(60) NOT NULL,
    muestra_tipo character varying(60) NOT NULL,
    tubo_recipiente character varying(80),
    estado character varying(30) DEFAULT 'pendiente_toma'::character varying NOT NULL,
    tomada_por bigint,
    tomada_en timestamp(0) with time zone,
    enviada_por bigint,
    enviada_en timestamp(0) with time zone,
    recibida_por bigint,
    recibida_en timestamp(0) with time zone,
    motivo_rechazo text,
    muestra_origen_id bigint,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.lab_muestras FORCE ROW LEVEL SECURITY;


--
-- Name: lab_muestras_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.lab_muestras_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: lab_muestras_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.lab_muestras_id_seq OWNED BY salud.lab_muestras.id;


--
-- Name: lab_orden_partidas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.lab_orden_partidas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    orden_id bigint NOT NULL,
    estudio_id bigint NOT NULL,
    estudio_codigo character varying(40) NOT NULL,
    estudio_nombre character varying(200) NOT NULL,
    estudio_version integer NOT NULL,
    origen character varying(20) DEFAULT 'propio'::character varying NOT NULL,
    proveedor_id bigint,
    convenio_id bigint,
    precio_paciente numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    costo_maquila numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    estado character varying(30) DEFAULT 'pendiente'::character varying NOT NULL,
    conciliado_en timestamp(0) with time zone,
    conciliacion_referencia character varying(100),
    conciliado_por bigint,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.lab_orden_partidas FORCE ROW LEVEL SECURITY;


--
-- Name: lab_orden_partidas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.lab_orden_partidas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: lab_orden_partidas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.lab_orden_partidas_id_seq OWNED BY salud.lab_orden_partidas.id;


--
-- Name: lab_ordenes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.lab_ordenes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    folio character varying(40) NOT NULL,
    paciente_id bigint NOT NULL,
    sucursal_id bigint,
    nota_id bigint,
    medico_id bigint,
    solicitado_por bigint NOT NULL,
    prioridad character varying(20) DEFAULT 'rutina'::character varying NOT NULL,
    estado character varying(30) DEFAULT 'solicitada'::character varying NOT NULL,
    indicaciones_clinicas text,
    solicitada_en timestamp(0) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    completada_en timestamp(0) with time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.lab_ordenes FORCE ROW LEVEL SECURITY;


--
-- Name: lab_ordenes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.lab_ordenes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: lab_ordenes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.lab_ordenes_id_seq OWNED BY salud.lab_ordenes.id;


--
-- Name: lab_proveedores; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.lab_proveedores (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nombre character varying(180) NOT NULL,
    razon_social character varying(200),
    rfc character varying(20),
    responsable_sanitario character varying(160),
    cedula_responsable character varying(40),
    contacto_nombre character varying(150),
    telefono character varying(40),
    email character varying(160),
    direccion character varying(255),
    sla_entrega_horas integer DEFAULT 24 NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.lab_proveedores FORCE ROW LEVEL SECURITY;


--
-- Name: lab_proveedores_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.lab_proveedores_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: lab_proveedores_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.lab_proveedores_id_seq OWNED BY salud.lab_proveedores.id;


--
-- Name: lab_resultados; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.lab_resultados (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    orden_id bigint NOT NULL,
    partida_id bigint NOT NULL,
    muestra_id bigint NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    estado character varying(20) NOT NULL,
    valores jsonb,
    observaciones text,
    adjunto_ruta character varying(255),
    adjunto_hash character varying(64),
    origen character varying(20) DEFAULT 'propio'::character varying NOT NULL,
    resultado_hash character varying(64) NOT NULL,
    motivo_correccion text,
    capturado_por bigint NOT NULL,
    capturado_en timestamp(0) with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    validado_por bigint,
    validado_en timestamp(0) with time zone
);

ALTER TABLE ONLY salud.lab_resultados FORCE ROW LEVEL SECURITY;


--
-- Name: liquidaciones_honorarios; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.liquidaciones_honorarios (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    profesional_id bigint NOT NULL,
    periodo_inicio date NOT NULL,
    periodo_fin date NOT NULL,
    total_cobrado numeric(12,2) NOT NULL,
    total_comision_bancaria numeric(12,2) NOT NULL,
    total_neto numeric(12,2) NOT NULL,
    total_honorarios numeric(12,2) NOT NULL,
    numero_cobros integer NOT NULL,
    estado character varying(20) DEFAULT 'borrador'::character varying NOT NULL,
    generada_por bigint NOT NULL,
    generada_en timestamp(0) without time zone NOT NULL,
    aprobada_por bigint,
    aprobada_en timestamp(0) without time zone,
    pagada_por bigint,
    pagada_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT liquidaciones_estado CHECK (((estado)::text = ANY ((ARRAY['borrador'::character varying, 'aprobada'::character varying, 'pagada'::character varying])::text[]))),
    CONSTRAINT liquidaciones_periodo CHECK ((periodo_fin >= periodo_inicio))
);

ALTER TABLE ONLY salud.liquidaciones_honorarios FORCE ROW LEVEL SECURITY;


--
-- Name: liquidaciones_honorarios_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.liquidaciones_honorarios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: liquidaciones_honorarios_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.liquidaciones_honorarios_id_seq OWNED BY salud.liquidaciones_honorarios.id;


--
-- Name: lotes_medicamentos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.lotes_medicamentos (
    id bigint NOT NULL,
    medicamento_id bigint NOT NULL,
    numero_lote character varying(255) NOT NULL,
    fecha_caducidad date NOT NULL,
    cantidad_inicial integer NOT NULL,
    cantidad_disponible integer NOT NULL,
    fecha_ingreso date NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone,
    tenant_id bigint,
    almacen_id bigint,
    unidades_por_caja integer DEFAULT 1 NOT NULL,
    costo_unitario numeric(12,4)
);

ALTER TABLE ONLY salud.lotes_medicamentos FORCE ROW LEVEL SECURITY;


--
-- Name: lotes_medicamentos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.lotes_medicamentos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: lotes_medicamentos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.lotes_medicamentos_id_seq OWNED BY salud.lotes_medicamentos.id;


--
-- Name: medicamento_categorias; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.medicamento_categorias (
    id bigint NOT NULL,
    tenant_id bigint,
    clave character varying(50) NOT NULL,
    nombre character varying(100) NOT NULL,
    descripcion character varying(255),
    requiere_receta_default boolean DEFAULT false NOT NULL,
    controlado_default boolean DEFAULT false NOT NULL,
    es_sistema boolean DEFAULT false NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.medicamento_categorias FORCE ROW LEVEL SECURITY;


--
-- Name: medicamento_categorias_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.medicamento_categorias_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: medicamento_categorias_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.medicamento_categorias_id_seq OWNED BY salud.medicamento_categorias.id;


--
-- Name: medicamentos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.medicamentos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nombre_comercial character varying(255) NOT NULL,
    principio_activo character varying(255),
    presentacion character varying(255),
    concentracion character varying(255),
    laboratorio character varying(255),
    stock_actual integer DEFAULT 0 NOT NULL,
    precio_venta numeric(10,2),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone,
    stock_minimo integer DEFAULT 0 NOT NULL,
    categoria character varying(50) DEFAULT 'medicamento'::character varying,
    uso_venta boolean DEFAULT false NOT NULL,
    uso_autoconsumo boolean DEFAULT true NOT NULL,
    costo_compra numeric(12,2),
    requiere_receta boolean DEFAULT false NOT NULL,
    controlado character varying(5),
    tasa_iva numeric(5,4) DEFAULT '0'::numeric NOT NULL,
    iva_validado_por bigint,
    iva_validado_en timestamp(0) without time zone,
    unidad character varying(20) DEFAULT 'pieza'::character varying NOT NULL,
    clave_prod_serv character varying(8),
    clave_unidad character varying(3),
    codigo_barras character varying(64),
    activo boolean DEFAULT true NOT NULL,
    CONSTRAINT medicamentos_controlado_check CHECK (((controlado IS NULL) OR ((controlado)::text = ANY ((ARRAY['I'::character varying, 'II'::character varying, 'III'::character varying, 'IV'::character varying, 'V'::character varying, 'VI'::character varying])::text[])))),
    CONSTRAINT medicamentos_precio_venta_check CHECK (((NOT uso_venta) OR (precio_venta IS NOT NULL))),
    CONSTRAINT medicamentos_uso_check CHECK ((uso_venta OR uso_autoconsumo))
);

ALTER TABLE ONLY salud.medicamentos FORCE ROW LEVEL SECURITY;


--
-- Name: medicamentos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.medicamentos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: medicamentos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.medicamentos_id_seq OWNED BY salud.medicamentos.id;


--
-- Name: medicos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.medicos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    empleado_id bigint,
    especialidad character varying(255) NOT NULL,
    cedula_profesional character varying(255),
    cedula_especialidad character varying(255),
    telefono character varying(20),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.medicos FORCE ROW LEVEL SECURITY;


--
-- Name: medicos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.medicos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: medicos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.medicos_id_seq OWNED BY salud.medicos.id;


--
-- Name: message_consents; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.message_consents (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    category character varying(20) NOT NULL,
    phone text NOT NULL,
    phone_hash character varying(64) NOT NULL,
    allowed boolean DEFAULT false NOT NULL,
    recorded_by bigint NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.message_consents FORCE ROW LEVEL SECURITY;


--
-- Name: notas_clinicas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.notas_clinicas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    encuentro_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    autor_id bigint NOT NULL,
    tipo_nota character varying(40) NOT NULL,
    contenido text NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    estado character varying(20) DEFAULT 'borrador'::character varying NOT NULL,
    firmada_en timestamp(0) without time zone,
    firmada_por bigint,
    firma_hash character varying(64),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.notas_clinicas FORCE ROW LEVEL SECURITY;


--
-- Name: notas_clinicas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.notas_clinicas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: notas_clinicas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.notas_clinicas_id_seq OWNED BY salud.notas_clinicas.id;


--
-- Name: pacientes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.pacientes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    nombres character varying(255) NOT NULL,
    apellidos character varying(255) NOT NULL,
    curp text,
    fecha_nacimiento date NOT NULL,
    sexo character varying(255) NOT NULL,
    tipo_sangre character varying(5),
    telefono text,
    email text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone,
    primer_apellido character varying(100),
    segundo_apellido character varying(100),
    entidad_nacimiento_clave character varying(2),
    entidad_residencia_clave character varying(2),
    municipio_residencia_cvegeo character varying(5),
    localidad_residencia_cvegeo character varying(9),
    codigo_postal character varying(5),
    nacionalidad_clave character varying(10),
    derechohabiencia_clave character varying(30),
    religion_clave character varying(20),
    lengua_indigena_clave character varying(15),
    formacion_academica_clave character varying(10),
    habla_lengua_indigena boolean DEFAULT false NOT NULL,
    se_considera_indigena boolean DEFAULT false NOT NULL,
    CONSTRAINT pacientes_sexo_check CHECK (((sexo)::text = ANY ((ARRAY['M'::character varying, 'F'::character varying, 'O'::character varying])::text[])))
);

ALTER TABLE ONLY salud.pacientes FORCE ROW LEVEL SECURITY;


--
-- Name: pacientes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.pacientes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: pacientes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.pacientes_id_seq OWNED BY salud.pacientes.id;


--
-- Name: paquete_partidas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.paquete_partidas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    paquete_id bigint NOT NULL,
    tipo character varying(10) NOT NULL,
    servicio_id bigint,
    medicamento_id bigint,
    articulo_general_id bigint,
    cantidad integer NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT paquete_partidas_ref_check CHECK (((((tipo)::text = 'servicio'::text) AND (servicio_id IS NOT NULL) AND (medicamento_id IS NULL) AND (articulo_general_id IS NULL)) OR (((tipo)::text = 'salud'::text) AND (medicamento_id IS NOT NULL) AND (servicio_id IS NULL) AND (articulo_general_id IS NULL)) OR (((tipo)::text = 'general'::text) AND (articulo_general_id IS NOT NULL) AND (servicio_id IS NULL) AND (medicamento_id IS NULL))))
);

ALTER TABLE ONLY salud.paquete_partidas FORCE ROW LEVEL SECURITY;


--
-- Name: paquete_partidas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.paquete_partidas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: paquete_partidas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.paquete_partidas_id_seq OWNED BY salud.paquete_partidas.id;


--
-- Name: paquetes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.paquetes (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    clave character varying(40) NOT NULL,
    nombre character varying(255) NOT NULL,
    sesiones smallint DEFAULT '1'::smallint NOT NULL,
    vigencia_dias smallint DEFAULT '90'::smallint NOT NULL,
    precio numeric(12,2) NOT NULL,
    tasa_iva numeric(5,4) DEFAULT '0'::numeric NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.paquetes FORCE ROW LEVEL SECURITY;


--
-- Name: paquetes_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.paquetes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: paquetes_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.paquetes_id_seq OWNED BY salud.paquetes.id;


--
-- Name: payment_orders; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.payment_orders (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    connection_id uuid NOT NULL,
    charge_data text NOT NULL,
    amount numeric(12,2) NOT NULL,
    state character varying(24) DEFAULT 'created'::character varying NOT NULL,
    preference_id character varying(255),
    checkout_url text,
    payment_id character varying(255),
    cobro_id bigint,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.payment_orders FORCE ROW LEVEL SECURITY;


--
-- Name: perfil_documento_tipos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.perfil_documento_tipos (
    id bigint NOT NULL,
    tenant_id bigint,
    clave character varying(50) NOT NULL,
    nombre character varying(100) NOT NULL,
    descripcion character varying(255),
    es_obligatorio_medico boolean DEFAULT false NOT NULL,
    es_sistema boolean DEFAULT false NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.perfil_documento_tipos FORCE ROW LEVEL SECURITY;


--
-- Name: perfil_documento_tipos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.perfil_documento_tipos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: perfil_documento_tipos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.perfil_documento_tipos_id_seq OWNED BY salud.perfil_documento_tipos.id;


--
-- Name: perfil_documentos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.perfil_documentos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    perfil_profesional_id bigint NOT NULL,
    user_id bigint NOT NULL,
    tipo_documento character varying(50) NOT NULL,
    nombre_archivo character varying(255) NOT NULL,
    archivo_path character varying(500) NOT NULL,
    mime_type character varying(100) NOT NULL,
    tamano_bytes bigint NOT NULL,
    hash_sha256 character varying(64),
    verificado boolean DEFAULT false NOT NULL,
    verificado_en timestamp(0) without time zone,
    verificado_por bigint,
    notas text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.perfil_documentos FORCE ROW LEVEL SECURITY;


--
-- Name: perfil_documentos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.perfil_documentos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: perfil_documentos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.perfil_documentos_id_seq OWNED BY salud.perfil_documentos.id;


--
-- Name: perfiles_profesionales; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.perfiles_profesionales (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    tipo character varying(30) NOT NULL,
    especialidad character varying(120),
    cedula_profesional character varying(30),
    cedula_especialidad character varying(30),
    rfc text,
    curp text,
    telefono text,
    fecha_contratacion date,
    esquema_pago character varying(20),
    salario_mensual numeric(12,2),
    porcentaje_comision numeric(5,2),
    consultorio_id bigint,
    color_agenda character varying(7),
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    acceso_farmacia boolean DEFAULT false NOT NULL,
    especialidad_id bigint,
    CONSTRAINT perfiles_comision_rango CHECK (((porcentaje_comision IS NULL) OR ((porcentaje_comision >= (0)::numeric) AND (porcentaje_comision <= (100)::numeric)))),
    CONSTRAINT perfiles_esquema_pago CHECK (((esquema_pago IS NULL) OR ((esquema_pago)::text = ANY ((ARRAY['nomina_fija'::character varying, 'colaboracion'::character varying])::text[]))))
);

ALTER TABLE ONLY salud.perfiles_profesionales FORCE ROW LEVEL SECURITY;


--
-- Name: perfiles_profesionales_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.perfiles_profesionales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: perfiles_profesionales_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.perfiles_profesionales_id_seq OWNED BY salud.perfiles_profesionales.id;


--
-- Name: perfiles_solicitud; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.perfiles_solicitud (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    departamento_id bigint,
    perfil character varying(125),
    catalogos jsonb NOT NULL,
    categorias jsonb,
    cuota_mensual numeric(12,2),
    activo boolean DEFAULT true NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT perfiles_solicitud_alcance_check CHECK (((departamento_id IS NULL) <> (perfil IS NULL))),
    CONSTRAINT perfiles_solicitud_cuota_check CHECK (((cuota_mensual IS NULL) OR (cuota_mensual >= (0)::numeric)))
);

ALTER TABLE ONLY salud.perfiles_solicitud FORCE ROW LEVEL SECURITY;


--
-- Name: perfiles_solicitud_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.perfiles_solicitud_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: perfiles_solicitud_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.perfiles_solicitud_id_seq OWNED BY salud.perfiles_solicitud.id;


--
-- Name: pos_devolucion_partidas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.pos_devolucion_partidas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    devolucion_id bigint NOT NULL,
    partida_venta_id bigint NOT NULL,
    cantidad integer NOT NULL,
    importe numeric(12,2) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT pos_devolucion_partidas_check CHECK (((cantidad > 0) AND (importe >= (0)::numeric)))
);

ALTER TABLE ONLY salud.pos_devolucion_partidas FORCE ROW LEVEL SECURITY;


--
-- Name: pos_devolucion_partidas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.pos_devolucion_partidas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: pos_devolucion_partidas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.pos_devolucion_partidas_id_seq OWNED BY salud.pos_devolucion_partidas.id;


--
-- Name: pos_devoluciones; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.pos_devoluciones (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    folio character varying(40) NOT NULL,
    venta_id bigint NOT NULL,
    turno_id bigint NOT NULL,
    autorizada_por bigint NOT NULL,
    motivo character varying(500) NOT NULL,
    total numeric(12,2) NOT NULL,
    metodo_reembolso character varying(20) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT pos_devoluciones_total_check CHECK ((total >= (0)::numeric))
);

ALTER TABLE ONLY salud.pos_devoluciones FORCE ROW LEVEL SECURITY;


--
-- Name: pos_devoluciones_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.pos_devoluciones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: pos_devoluciones_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.pos_devoluciones_id_seq OWNED BY salud.pos_devoluciones.id;


--
-- Name: pos_turnos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.pos_turnos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    sucursal_id bigint NOT NULL,
    almacen_id bigint NOT NULL,
    caja character varying(40) DEFAULT 'principal'::character varying NOT NULL,
    abierto_por bigint NOT NULL,
    abierto_en timestamp(0) without time zone NOT NULL,
    fondo_inicial numeric(12,2) NOT NULL,
    cerrado_por bigint,
    cerrado_en timestamp(0) without time zone,
    efectivo_esperado numeric(12,2),
    efectivo_contado numeric(12,2),
    diferencia numeric(12,2),
    resumen jsonb,
    estado character varying(10) DEFAULT 'abierto'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT pos_turnos_estado_check CHECK ((((estado)::text = ANY ((ARRAY['abierto'::character varying, 'cerrado'::character varying])::text[])) AND (fondo_inicial >= (0)::numeric)))
);

ALTER TABLE ONLY salud.pos_turnos FORCE ROW LEVEL SECURITY;


--
-- Name: pos_turnos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.pos_turnos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: pos_turnos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.pos_turnos_id_seq OWNED BY salud.pos_turnos.id;


--
-- Name: pos_venta_partidas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.pos_venta_partidas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    venta_id bigint NOT NULL,
    catalogo character varying(10) NOT NULL,
    medicamento_id bigint,
    articulo_general_id bigint,
    lote_id bigint,
    existencia_id bigint,
    descripcion character varying(255) NOT NULL,
    cantidad integer NOT NULL,
    cantidad_devuelta integer DEFAULT 0 NOT NULL,
    precio_unitario numeric(12,2) NOT NULL,
    costo_unitario numeric(12,4),
    descuento numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    tasa_iva numeric(5,4) NOT NULL,
    iva numeric(12,2) NOT NULL,
    importe numeric(12,2) NOT NULL,
    receta_partida smallint,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT pos_partidas_cantidades_check CHECK (((cantidad > 0) AND (cantidad_devuelta <= cantidad) AND (descuento >= (0)::numeric) AND (importe >= (0)::numeric))),
    CONSTRAINT pos_partidas_catalogo_check CHECK (((((catalogo)::text = 'salud'::text) AND (medicamento_id IS NOT NULL) AND (articulo_general_id IS NULL)) OR (((catalogo)::text = 'general'::text) AND (articulo_general_id IS NOT NULL) AND (medicamento_id IS NULL))))
);

ALTER TABLE ONLY salud.pos_venta_partidas FORCE ROW LEVEL SECURITY;


--
-- Name: pos_venta_partidas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.pos_venta_partidas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: pos_venta_partidas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.pos_venta_partidas_id_seq OWNED BY salud.pos_venta_partidas.id;


--
-- Name: pos_ventas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.pos_ventas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    folio character varying(40) NOT NULL,
    turno_id bigint NOT NULL,
    almacen_id bigint NOT NULL,
    paciente_id bigint,
    vendedor_id bigint NOT NULL,
    idempotency_key uuid NOT NULL,
    subtotal numeric(12,2) NOT NULL,
    descuento numeric(12,2) DEFAULT '0'::numeric NOT NULL,
    iva numeric(12,2) NOT NULL,
    total numeric(12,2) NOT NULL,
    metodo character varying(20) NOT NULL,
    plazo_meses smallint DEFAULT '1'::smallint NOT NULL,
    cobro_id bigint,
    receta_folio character varying(40),
    estado character varying(25) DEFAULT 'pagada'::character varying NOT NULL,
    por_facturar boolean DEFAULT true NOT NULL,
    motivo_descuento character varying(255),
    huella character varying(64) NOT NULL,
    borrador jsonb,
    cancelada_por bigint,
    cancelada_en timestamp(0) without time zone,
    motivo_cancelacion character varying(255),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT pos_ventas_cobro_check CHECK ((((estado)::text = 'pendiente_autorizacion'::text) OR (total = (0)::numeric) OR (cobro_id IS NOT NULL))),
    CONSTRAINT pos_ventas_estado_check CHECK (((estado)::text = ANY ((ARRAY['pendiente_autorizacion'::character varying, 'pagada'::character varying, 'cancelada'::character varying, 'devuelta_parcial'::character varying, 'devuelta'::character varying])::text[]))),
    CONSTRAINT pos_ventas_montos_check CHECK (((subtotal >= (0)::numeric) AND (descuento >= (0)::numeric) AND (iva >= (0)::numeric) AND (total >= (0)::numeric)))
);

ALTER TABLE ONLY salud.pos_ventas FORCE ROW LEVEL SECURITY;


--
-- Name: pos_ventas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.pos_ventas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: pos_ventas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.pos_ventas_id_seq OWNED BY salud.pos_ventas.id;


--
-- Name: print_agents; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.print_agents (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    sucursal_id bigint NOT NULL,
    edge_device_id uuid NOT NULL,
    name character varying(100) NOT NULL,
    token_hash character varying(64) NOT NULL,
    capabilities jsonb DEFAULT '[]'::jsonb NOT NULL,
    last_seen_at timestamp(0) without time zone,
    revoked_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.print_agents FORCE ROW LEVEL SECURITY;


--
-- Name: receta_cierres; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.receta_cierres (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    solicitud_id uuid NOT NULL,
    operacion_id uuid NOT NULL,
    tipo character varying(12) NOT NULL,
    sustituta_id uuid,
    realizado_por bigint NOT NULL,
    motivo character varying(1000) NOT NULL,
    ocurrido_en timestamp(0) without time zone NOT NULL,
    CONSTRAINT receta_cierre_values CHECK (((((tipo)::text = 'cancelada'::text) AND (sustituta_id IS NULL)) OR (((tipo)::text = 'sustituida'::text) AND (sustituta_id IS NOT NULL) AND (sustituta_id <> solicitud_id))))
);

ALTER TABLE ONLY salud.receta_cierres FORCE ROW LEVEL SECURITY;


--
-- Name: receta_entregas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.receta_entregas (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    solicitud_id uuid NOT NULL,
    operacion_id uuid NOT NULL,
    partida integer NOT NULL,
    cantidad integer NOT NULL,
    tipo character varying(12) NOT NULL,
    almacen_id bigint NOT NULL,
    entrega_origen_id uuid,
    movimiento_origen_id bigint,
    realizado_por bigint NOT NULL,
    motivo character varying(1000) NOT NULL,
    ocurrido_en timestamp(0) without time zone NOT NULL,
    CONSTRAINT receta_entrega_values CHECK ((((cantidad >= 1) AND (cantidad <= 1000000)) AND (partida >= 0) AND ((((tipo)::text = 'entrega'::text) AND (entrega_origen_id IS NULL) AND (movimiento_origen_id IS NULL)) OR (((tipo)::text = 'devolucion'::text) AND (entrega_origen_id IS NOT NULL) AND (movimiento_origen_id IS NOT NULL)))))
);

ALTER TABLE ONLY salud.receta_entregas FORCE ROW LEVEL SECURITY;


--
-- Name: receta_medicamento; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.receta_medicamento (
    id bigint NOT NULL,
    receta_id bigint NOT NULL,
    medicamento_id bigint,
    medicamento_texto character varying(255),
    dosis character varying(255) NOT NULL,
    frecuencia character varying(255) NOT NULL,
    duracion character varying(255) NOT NULL,
    indicaciones_especificas text,
    cantidad_surtida integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: receta_medicamento_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.receta_medicamento_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: receta_medicamento_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.receta_medicamento_id_seq OWNED BY salud.receta_medicamento.id;


--
-- Name: receta_solicitudes; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.receta_solicitudes (
    id uuid NOT NULL,
    tenant_id bigint NOT NULL,
    nota_id bigint NOT NULL,
    nota_version integer NOT NULL,
    nota_hash character varying(64) NOT NULL,
    folio character varying(29) NOT NULL,
    enviada_por bigint NOT NULL,
    enviada_en timestamp(0) without time zone NOT NULL
);

ALTER TABLE ONLY salud.receta_solicitudes FORCE ROW LEVEL SECURITY;


--
-- Name: recetas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.recetas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    consulta_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    medico_id bigint NOT NULL,
    indicaciones_generales text,
    estado character varying(255) DEFAULT 'Emitida'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    deleted_at timestamp(0) without time zone,
    CONSTRAINT recetas_estado_check CHECK (((estado)::text = ANY ((ARRAY['Emitida'::character varying, 'Surtida_Parcial'::character varying, 'Surtida_Total'::character varying, 'Cancelada'::character varying])::text[])))
);

ALTER TABLE ONLY salud.recetas FORCE ROW LEVEL SECURITY;


--
-- Name: recetas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.recetas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: recetas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.recetas_id_seq OWNED BY salud.recetas.id;


--
-- Name: recurso_asignaciones; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.recurso_asignaciones (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    consultorio_id bigint NOT NULL,
    vigente_desde date NOT NULL,
    vigente_hasta date,
    asignado_por bigint NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT recurso_asignaciones_vigencia_check CHECK (((vigente_hasta IS NULL) OR (vigente_hasta >= vigente_desde)))
);

ALTER TABLE ONLY salud.recurso_asignaciones FORCE ROW LEVEL SECURITY;


--
-- Name: recurso_asignaciones_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.recurso_asignaciones_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: recurso_asignaciones_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.recurso_asignaciones_id_seq OWNED BY salud.recurso_asignaciones.id;


--
-- Name: revisiones_juridicas; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.revisiones_juridicas (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    scope character varying(30) NOT NULL,
    decision character varying(20) DEFAULT 'registrada'::character varying NOT NULL,
    evidence text NOT NULL,
    valid_until timestamp(0) without time zone NOT NULL,
    created_at timestamp(0) without time zone NOT NULL
);

ALTER TABLE ONLY salud.revisiones_juridicas FORCE ROW LEVEL SECURITY;


--
-- Name: revisiones_juridicas_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.revisiones_juridicas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: revisiones_juridicas_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.revisiones_juridicas_id_seq OWNED BY salud.revisiones_juridicas.id;


--
-- Name: sellos_tiempo_clinicos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.sellos_tiempo_clinicos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    firma_id bigint NOT NULL,
    user_id bigint NOT NULL,
    response_hash character varying(64) NOT NULL,
    evidence text NOT NULL,
    created_at timestamp(0) without time zone NOT NULL
);

ALTER TABLE ONLY salud.sellos_tiempo_clinicos FORCE ROW LEVEL SECURITY;


--
-- Name: sellos_tiempo_clinicos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.sellos_tiempo_clinicos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: sellos_tiempo_clinicos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.sellos_tiempo_clinicos_id_seq OWNED BY salud.sellos_tiempo_clinicos.id;


--
-- Name: servicio_insumos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.servicio_insumos (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    servicio_id bigint NOT NULL,
    tipo_insumo character varying(20) DEFAULT 'general'::character varying NOT NULL,
    articulo_general_id bigint,
    medicamento_id bigint,
    descripcion character varying(255),
    cantidad numeric(10,2) DEFAULT '1'::numeric NOT NULL,
    unidad_medida_id bigint,
    aplicacion character varying(20) DEFAULT 'por_sesion'::character varying NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT servicio_insumos_aplicacion_check CHECK (((aplicacion)::text = ANY ((ARRAY['por_sesion'::character varying, 'por_ciclo'::character varying])::text[]))),
    CONSTRAINT servicio_insumos_tipo_check CHECK (((tipo_insumo)::text = ANY ((ARRAY['general'::character varying, 'medicamento'::character varying, 'libre'::character varying])::text[])))
);

ALTER TABLE ONLY salud.servicio_insumos FORCE ROW LEVEL SECURITY;


--
-- Name: servicio_insumos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.servicio_insumos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: servicio_insumos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.servicio_insumos_id_seq OWNED BY salud.servicio_insumos.id;


--
-- Name: servicio_precios; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.servicio_precios (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    servicio_id bigint NOT NULL,
    precio_anterior numeric(12,2),
    precio_nuevo numeric(12,2) NOT NULL,
    cambiado_por bigint NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.servicio_precios FORCE ROW LEVEL SECURITY;


--
-- Name: servicio_precios_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.servicio_precios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: servicio_precios_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.servicio_precios_id_seq OWNED BY salud.servicio_precios.id;


--
-- Name: servicio_tipos; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.servicio_tipos (
    id bigint NOT NULL,
    tenant_id bigint,
    clave character varying(50) NOT NULL,
    nombre character varying(100) NOT NULL,
    descripcion character varying(255),
    duracion_default_minutos integer DEFAULT 30 NOT NULL,
    es_agendable_default boolean DEFAULT true NOT NULL,
    es_sistema boolean DEFAULT false NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    orden integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);

ALTER TABLE ONLY salud.servicio_tipos FORCE ROW LEVEL SECURITY;


--
-- Name: servicio_tipos_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.servicio_tipos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: servicio_tipos_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.servicio_tipos_id_seq OWNED BY salud.servicio_tipos.id;


--
-- Name: servicios; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.servicios (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    clave character varying(40) NOT NULL,
    nombre character varying(255) NOT NULL,
    tipo character varying(50) NOT NULL,
    duracion_minutos smallint DEFAULT '30'::smallint NOT NULL,
    precio numeric(12,2) NOT NULL,
    tasa_iva numeric(5,4) DEFAULT '0'::numeric NOT NULL,
    clave_prod_serv character varying(8),
    clave_unidad character varying(3),
    agendable boolean DEFAULT true NOT NULL,
    recurso_tipo character varying(20),
    activo boolean DEFAULT false NOT NULL,
    iva_validado_por bigint,
    iva_validado_en timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    sesiones_minimas smallint DEFAULT '1'::smallint NOT NULL,
    multiplo_sesiones smallint DEFAULT '1'::smallint NOT NULL,
    frecuencia_unidad character varying(15) DEFAULT 'ninguna'::character varying NOT NULL,
    frecuencia_intervalo smallint DEFAULT '1'::smallint NOT NULL,
    notas_protocolo text,
    CONSTRAINT servicios_activo_iva_check CHECK (((NOT activo) OR (iva_validado_en IS NOT NULL))),
    CONSTRAINT servicios_iva_check CHECK (((tasa_iva = ANY (ARRAY[(0)::numeric, 0.16])) AND (precio >= (0)::numeric)))
);

ALTER TABLE ONLY salud.servicios FORCE ROW LEVEL SECURITY;


--
-- Name: servicios_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.servicios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: servicios_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.servicios_id_seq OWNED BY salud.servicios.id;


--
-- Name: signos_vitales; Type: TABLE; Schema: salud; Owner: -
--

CREATE TABLE salud.signos_vitales (
    id bigint NOT NULL,
    consulta_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    peso numeric(5,2),
    talla numeric(4,2),
    temperatura numeric(4,1),
    tension_arterial character varying(10),
    frecuencia_cardiaca integer,
    frecuencia_respiratoria integer,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: COLUMN signos_vitales.peso; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.signos_vitales.peso IS 'Peso en kg';


--
-- Name: COLUMN signos_vitales.talla; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.signos_vitales.talla IS 'Talla en metros';


--
-- Name: COLUMN signos_vitales.temperatura; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.signos_vitales.temperatura IS 'Temperatura en C';


--
-- Name: COLUMN signos_vitales.tension_arterial; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.signos_vitales.tension_arterial IS 'Sistólica/Diastólica';


--
-- Name: COLUMN signos_vitales.frecuencia_cardiaca; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.signos_vitales.frecuencia_cardiaca IS 'LPM';


--
-- Name: COLUMN signos_vitales.frecuencia_respiratoria; Type: COMMENT; Schema: salud; Owner: -
--

COMMENT ON COLUMN salud.signos_vitales.frecuencia_respiratoria IS 'RPM';


--
-- Name: signos_vitales_id_seq; Type: SEQUENCE; Schema: salud; Owner: -
--

CREATE SEQUENCE salud.signos_vitales_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: signos_vitales_id_seq; Type: SEQUENCE OWNED BY; Schema: salud; Owner: -
--

ALTER SEQUENCE salud.signos_vitales_id_seq OWNED BY salud.signos_vitales.id;


--
-- Name: access_exceptions; Type: TABLE; Schema: security; Owner: -
--

CREATE TABLE security.access_exceptions (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    tipo character varying(30) DEFAULT 'guardia_remota'::character varying NOT NULL,
    motivo text NOT NULL,
    valido_desde timestamp(0) with time zone NOT NULL,
    valido_hasta timestamp(0) with time zone NOT NULL,
    status character varying(20) DEFAULT 'aprobada'::character varying NOT NULL,
    aprobado_por bigint,
    aprobado_at timestamp(0) with time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT access_exceptions_dates_check CHECK ((valido_hasta > valido_desde)),
    CONSTRAINT access_exceptions_motivo_min_length CHECK ((length(TRIM(BOTH FROM motivo)) >= 15)),
    CONSTRAINT access_exceptions_status_check CHECK (((status)::text = ANY ((ARRAY['pendiente'::character varying, 'aprobada'::character varying, 'rechazada'::character varying, 'revocada'::character varying])::text[])))
);

ALTER TABLE ONLY security.access_exceptions FORCE ROW LEVEL SECURITY;


--
-- Name: access_exceptions_id_seq; Type: SEQUENCE; Schema: security; Owner: -
--

CREATE SEQUENCE security.access_exceptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: access_exceptions_id_seq; Type: SEQUENCE OWNED BY; Schema: security; Owner: -
--

ALTER SEQUENCE security.access_exceptions_id_seq OWNED BY security.access_exceptions.id;


--
-- Name: break_glass_accesses; Type: TABLE; Schema: security; Owner: -
--

CREATE TABLE security.break_glass_accesses (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    paciente_id bigint NOT NULL,
    motivo text NOT NULL,
    expires_at timestamp(0) with time zone NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT break_glass_motivo_min_length CHECK ((length(TRIM(BOTH FROM motivo)) >= 15))
);

ALTER TABLE ONLY security.break_glass_accesses FORCE ROW LEVEL SECURITY;


--
-- Name: break_glass_accesses_id_seq; Type: SEQUENCE; Schema: security; Owner: -
--

CREATE SEQUENCE security.break_glass_accesses_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: break_glass_accesses_id_seq; Type: SEQUENCE OWNED BY; Schema: security; Owner: -
--

ALTER SEQUENCE security.break_glass_accesses_id_seq OWNED BY security.break_glass_accesses.id;


--
-- Name: data_access_log; Type: TABLE; Schema: security; Owner: -
--

CREATE TABLE security.data_access_log (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    especialidad_usuario character varying(100),
    accion character varying(50) NOT NULL,
    recurso character varying(100) NOT NULL,
    recurso_id bigint,
    paciente_id bigint,
    pestana character varying(100),
    vista character varying(30) DEFAULT 'secuencial'::character varying NOT NULL,
    motivo text,
    ip character varying(45),
    dispositivo_id character varying(100),
    user_agent_hash character varying(64),
    created_at timestamp(0) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT data_access_log_accion_check CHECK (((accion)::text = ANY ((ARRAY['ver'::character varying, 'ver_expediente_completo'::character varying, 'ver_pestana'::character varying, 'buscar'::character varying, 'imprimir'::character varying, 'descargar'::character varying, 'exportar'::character varying, 'romper_cristal'::character varying])::text[]))),
    CONSTRAINT data_access_log_vista_check CHECK (((vista)::text = ANY ((ARRAY['secuencial'::character varying, 'pestana'::character varying])::text[])))
);

ALTER TABLE ONLY security.data_access_log FORCE ROW LEVEL SECURITY;


--
-- Name: data_access_log_id_seq; Type: SEQUENCE; Schema: security; Owner: -
--

CREATE SEQUENCE security.data_access_log_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: data_access_log_id_seq; Type: SEQUENCE OWNED BY; Schema: security; Owner: -
--

ALTER SEQUENCE security.data_access_log_id_seq OWNED BY security.data_access_log.id;


--
-- Name: data_exports; Type: TABLE; Schema: security; Owner: -
--

CREATE TABLE security.data_exports (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    folio character varying(50) NOT NULL,
    tipo character varying(50) DEFAULT 'respaldo_completo'::character varying NOT NULL,
    solicitante_id bigint NOT NULL,
    motivo_solicitud text NOT NULL,
    estado character varying(30) DEFAULT 'pendiente'::character varying NOT NULL,
    aprobador_id bigint,
    motivo_resolucion text,
    resuelto_en timestamp(0) without time zone,
    archivo_path character varying(500),
    archivo_sha256 character varying(64),
    archivo_tamano_bytes bigint,
    token_descarga character varying(64),
    expira_en timestamp(0) without time zone,
    descargado_en timestamp(0) without time zone,
    solicitud_ip character varying(45),
    solicitud_user_agent text,
    descarga_ip character varying(45),
    descarga_user_agent text,
    metadatos jsonb,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT data_exports_estado_check CHECK (((estado)::text = ANY ((ARRAY['pendiente'::character varying, 'aprobada'::character varying, 'rechazada'::character varying, 'descargada'::character varying, 'expirada'::character varying])::text[]))),
    CONSTRAINT data_exports_no_autoapproval CHECK (((aprobador_id IS NULL) OR (aprobador_id <> solicitante_id)))
);

ALTER TABLE ONLY security.data_exports FORCE ROW LEVEL SECURITY;


--
-- Name: data_exports_id_seq; Type: SEQUENCE; Schema: security; Owner: -
--

CREATE SEQUENCE security.data_exports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: data_exports_id_seq; Type: SEQUENCE OWNED BY; Schema: security; Owner: -
--

ALTER SEQUENCE security.data_exports_id_seq OWNED BY security.data_exports.id;


--
-- Name: query_policies; Type: TABLE; Schema: security; Owner: -
--

CREATE TABLE security.query_policies (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    role character varying(50),
    user_id bigint,
    window_minutes integer DEFAULT 60 NOT NULL,
    warning_threshold integer DEFAULT 20 NOT NULL,
    block_threshold integer DEFAULT 40 NOT NULL,
    action_on_block character varying(30) DEFAULT 'suspend_session'::character varying NOT NULL,
    alert_channels jsonb,
    allowed_hours_start time(0) without time zone,
    allowed_hours_end time(0) without time zone,
    allowed_days jsonb,
    mode character varying(20) DEFAULT 'enforce'::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT query_policies_action_check CHECK (((action_on_block)::text = ANY ((ARRAY['alert_only'::character varying, 'suspend_session'::character varying, 'suspend_account'::character varying])::text[]))),
    CONSTRAINT query_policies_block_check CHECK (((block_threshold >= warning_threshold) AND (block_threshold <= 1000))),
    CONSTRAINT query_policies_mode_check CHECK (((mode)::text = ANY ((ARRAY['off'::character varying, 'audit'::character varying, 'enforce'::character varying])::text[]))),
    CONSTRAINT query_policies_warning_check CHECK (((warning_threshold >= 1) AND (warning_threshold <= 500))),
    CONSTRAINT query_policies_window_check CHECK (((window_minutes >= 5) AND (window_minutes <= 1440)))
);

ALTER TABLE ONLY security.query_policies FORCE ROW LEVEL SECURITY;


--
-- Name: query_policies_id_seq; Type: SEQUENCE; Schema: security; Owner: -
--

CREATE SEQUENCE security.query_policies_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: query_policies_id_seq; Type: SEQUENCE OWNED BY; Schema: security; Owner: -
--

ALTER SEQUENCE security.query_policies_id_seq OWNED BY security.query_policies.id;


--
-- Name: registered_devices; Type: TABLE; Schema: security; Owner: -
--

CREATE TABLE security.registered_devices (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    user_id bigint NOT NULL,
    device_uuid character varying(64) NOT NULL,
    device_name character varying(100) NOT NULL,
    fingerprint_hash character varying(64),
    platform character varying(50),
    status character varying(20) DEFAULT 'pendiente'::character varying NOT NULL,
    approved_by bigint,
    approved_at timestamp(0) with time zone,
    revoked_at timestamp(0) with time zone,
    last_seen_at timestamp(0) with time zone,
    last_ip character varying(45),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT registered_devices_status_check CHECK (((status)::text = ANY ((ARRAY['pendiente'::character varying, 'aprobado'::character varying, 'revocado'::character varying])::text[])))
);

ALTER TABLE ONLY security.registered_devices FORCE ROW LEVEL SECURITY;


--
-- Name: registered_devices_id_seq; Type: SEQUENCE; Schema: security; Owner: -
--

CREATE SEQUENCE security.registered_devices_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: registered_devices_id_seq; Type: SEQUENCE OWNED BY; Schema: security; Owner: -
--

ALTER SEQUENCE security.registered_devices_id_seq OWNED BY security.registered_devices.id;


--
-- Name: tenant_access_policies; Type: TABLE; Schema: security; Owner: -
--

CREATE TABLE security.tenant_access_policies (
    id bigint NOT NULL,
    tenant_id bigint NOT NULL,
    mode character varying(30) DEFAULT 'abierto'::character varying NOT NULL,
    allowed_cidrs jsonb DEFAULT '[]'::jsonb NOT NULL,
    role_schedules jsonb DEFAULT '{}'::jsonb NOT NULL,
    enforce_schedule boolean DEFAULT false NOT NULL,
    updated_by bigint,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    CONSTRAINT tenant_access_policies_mode_check CHECK (((mode)::text = ANY ((ARRAY['abierto'::character varying, 'red'::character varying, 'red_y_dispositivo'::character varying])::text[])))
);

ALTER TABLE ONLY security.tenant_access_policies FORCE ROW LEVEL SECURITY;


--
-- Name: tenant_access_policies_id_seq; Type: SEQUENCE; Schema: security; Owner: -
--

CREATE SEQUENCE security.tenant_access_policies_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: tenant_access_policies_id_seq; Type: SEQUENCE OWNED BY; Schema: security; Owner: -
--

ALTER SEQUENCE security.tenant_access_policies_id_seq OWNED BY security.tenant_access_policies.id;


--
-- Name: cie9mc_procedimientos id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.cie9mc_procedimientos ALTER COLUMN id SET DEFAULT nextval('catalogos.cie9mc_procedimientos_id_seq'::regclass);


--
-- Name: cif_discapacidad id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.cif_discapacidad ALTER COLUMN id SET DEFAULT nextval('catalogos.cif_discapacidad_id_seq'::regclass);


--
-- Name: codigos_postales id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.codigos_postales ALTER COLUMN id SET DEFAULT nextval('catalogos.codigos_postales_id_seq'::regclass);


--
-- Name: dgis_catalogos_generales id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.dgis_catalogos_generales ALTER COLUMN id SET DEFAULT nextval('catalogos.dgis_catalogos_generales_id_seq'::regclass);


--
-- Name: establecimientos_clues id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.establecimientos_clues ALTER COLUMN id SET DEFAULT nextval('catalogos.establecimientos_clues_id_seq'::regclass);


--
-- Name: formacion_academica id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.formacion_academica ALTER COLUMN id SET DEFAULT nextval('catalogos.formacion_academica_id_seq'::regclass);


--
-- Name: lenguas_indigenas id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.lenguas_indigenas ALTER COLUMN id SET DEFAULT nextval('catalogos.lenguas_indigenas_id_seq'::regclass);


--
-- Name: localidades id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.localidades ALTER COLUMN id SET DEFAULT nextval('catalogos.localidades_id_seq'::regclass);


--
-- Name: municipios id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.municipios ALTER COLUMN id SET DEFAULT nextval('catalogos.municipios_id_seq'::regclass);


--
-- Name: nacionalidades id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.nacionalidades ALTER COLUMN id SET DEFAULT nextval('catalogos.nacionalidades_id_seq'::regclass);


--
-- Name: religiones id; Type: DEFAULT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.religiones ALTER COLUMN id SET DEFAULT nextval('catalogos.religiones_id_seq'::regclass);


--
-- Name: almacen_categorias id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_categorias ALTER COLUMN id SET DEFAULT nextval('public.almacen_categorias_id_seq'::regclass);


--
-- Name: almacen_general_existencias id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_existencias ALTER COLUMN id SET DEFAULT nextval('public.almacen_general_existencias_id_seq'::regclass);


--
-- Name: almacen_general_movimientos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_movimientos ALTER COLUMN id SET DEFAULT nextval('public.almacen_general_movimientos_id_seq'::regclass);


--
-- Name: articulos_generales id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.articulos_generales ALTER COLUMN id SET DEFAULT nextval('public.articulos_generales_id_seq'::regclass);


--
-- Name: catalogo_unidades_medida id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.catalogo_unidades_medida ALTER COLUMN id SET DEFAULT nextval('public.catalogo_unidades_medida_id_seq'::regclass);


--
-- Name: cliente_documentos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cliente_documentos ALTER COLUMN id SET DEFAULT nextval('public.cliente_documentos_id_seq'::regclass);


--
-- Name: clientes id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clientes ALTER COLUMN id SET DEFAULT nextval('public.clientes_id_seq'::regclass);


--
-- Name: cuenta_movimientos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_movimientos ALTER COLUMN id SET DEFAULT nextval('public.cuenta_movimientos_id_seq'::regclass);


--
-- Name: cuenta_pagos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_pagos ALTER COLUMN id SET DEFAULT nextval('public.cuenta_pagos_id_seq'::regclass);


--
-- Name: cuentas_paciente id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuentas_paciente ALTER COLUMN id SET DEFAULT nextval('public.cuentas_paciente_id_seq'::regclass);


--
-- Name: diagnostico_ordenes id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_ordenes ALTER COLUMN id SET DEFAULT nextval('public.diagnostico_ordenes_id_seq'::regclass);


--
-- Name: diagnostico_resultados id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_resultados ALTER COLUMN id SET DEFAULT nextval('public.diagnostico_resultados_id_seq'::regclass);


--
-- Name: facturacion_comprobantes id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_comprobantes ALTER COLUMN id SET DEFAULT nextval('public.facturacion_comprobantes_id_seq'::regclass);


--
-- Name: facturacion_csd id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_csd ALTER COLUMN id SET DEFAULT nextval('public.facturacion_csd_id_seq'::regclass);


--
-- Name: failed_jobs id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs ALTER COLUMN id SET DEFAULT nextval('public.failed_jobs_id_seq'::regclass);


--
-- Name: gobierno_acciones_correctivas id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_acciones_correctivas ALTER COLUMN id SET DEFAULT nextval('public.gobierno_acciones_correctivas_id_seq'::regclass);


--
-- Name: gobierno_evidencias id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_evidencias ALTER COLUMN id SET DEFAULT nextval('public.gobierno_evidencias_id_seq'::regclass);


--
-- Name: gobierno_registros id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_registros ALTER COLUMN id SET DEFAULT nextval('public.gobierno_registros_id_seq'::regclass);


--
-- Name: hospital_admisiones id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_admisiones ALTER COLUMN id SET DEFAULT nextval('public.hospital_admisiones_id_seq'::regclass);


--
-- Name: hospital_camas id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_camas ALTER COLUMN id SET DEFAULT nextval('public.hospital_camas_id_seq'::regclass);


--
-- Name: hospital_traslados id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_traslados ALTER COLUMN id SET DEFAULT nextval('public.hospital_traslados_id_seq'::regclass);


--
-- Name: integracion_eventos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.integracion_eventos ALTER COLUMN id SET DEFAULT nextval('public.integracion_eventos_id_seq'::regclass);


--
-- Name: jobs id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs ALTER COLUMN id SET DEFAULT nextval('public.jobs_id_seq'::regclass);


--
-- Name: licencia_historial id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencia_historial ALTER COLUMN id SET DEFAULT nextval('public.licencia_historial_id_seq'::regclass);


--
-- Name: licencias id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencias ALTER COLUMN id SET DEFAULT nextval('public.licencias_id_seq'::regclass);


--
-- Name: modulo_plan id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulo_plan ALTER COLUMN id SET DEFAULT nextval('public.modulo_plan_id_seq'::regclass);


--
-- Name: modulo_tenant id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulo_tenant ALTER COLUMN id SET DEFAULT nextval('public.modulo_tenant_id_seq'::regclass);


--
-- Name: modulos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulos ALTER COLUMN id SET DEFAULT nextval('public.modulos_id_seq'::regclass);


--
-- Name: nomina_conceptos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_conceptos ALTER COLUMN id SET DEFAULT nextval('public.nomina_conceptos_id_seq'::regclass);


--
-- Name: nomina_corridas id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_corridas ALTER COLUMN id SET DEFAULT nextval('public.nomina_corridas_id_seq'::regclass);


--
-- Name: nomina_documentos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_documentos ALTER COLUMN id SET DEFAULT nextval('public.nomina_documentos_id_seq'::regclass);


--
-- Name: nomina_partidas id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_partidas ALTER COLUMN id SET DEFAULT nextval('public.nomina_partidas_id_seq'::regclass);


--
-- Name: nomina_periodos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_periodos ALTER COLUMN id SET DEFAULT nextval('public.nomina_periodos_id_seq'::regclass);


--
-- Name: permisos_temporales id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permisos_temporales ALTER COLUMN id SET DEFAULT nextval('public.permisos_temporales_id_seq'::regclass);


--
-- Name: permissions id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permissions ALTER COLUMN id SET DEFAULT nextval('public.permissions_id_seq'::regclass);


--
-- Name: personal_access_tokens id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_access_tokens ALTER COLUMN id SET DEFAULT nextval('public.personal_access_tokens_id_seq'::regclass);


--
-- Name: planes id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.planes ALTER COLUMN id SET DEFAULT nextval('public.planes_id_seq'::regclass);


--
-- Name: platform_backups id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_backups ALTER COLUMN id SET DEFAULT nextval('public.platform_backups_id_seq'::regclass);


--
-- Name: platform_mail_settings id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_mail_settings ALTER COLUMN id SET DEFAULT nextval('public.platform_mail_settings_id_seq'::regclass);


--
-- Name: quirofano_casos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.quirofano_casos ALTER COLUMN id SET DEFAULT nextval('public.quirofano_casos_id_seq'::regclass);


--
-- Name: roles id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles ALTER COLUMN id SET DEFAULT nextval('public.roles_id_seq'::regclass);


--
-- Name: rrhh_acciones_riesgo id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_acciones_riesgo ALTER COLUMN id SET DEFAULT nextval('public.rrhh_acciones_riesgo_id_seq'::regclass);


--
-- Name: rrhh_asistencias id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_asistencias ALTER COLUMN id SET DEFAULT nextval('public.rrhh_asistencias_id_seq'::regclass);


--
-- Name: rrhh_contratos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_contratos ALTER COLUMN id SET DEFAULT nextval('public.rrhh_contratos_id_seq'::regclass);


--
-- Name: rrhh_cuentas_bancarias id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_cuentas_bancarias ALTER COLUMN id SET DEFAULT nextval('public.rrhh_cuentas_bancarias_id_seq'::regclass);


--
-- Name: rrhh_departamentos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_departamentos ALTER COLUMN id SET DEFAULT nextval('public.rrhh_departamentos_id_seq'::regclass);


--
-- Name: rrhh_documentos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_documentos ALTER COLUMN id SET DEFAULT nextval('public.rrhh_documentos_id_seq'::regclass);


--
-- Name: rrhh_empleados id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados ALTER COLUMN id SET DEFAULT nextval('public.rrhh_empleados_id_seq'::regclass);


--
-- Name: rrhh_incapacidades id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_incapacidades ALTER COLUMN id SET DEFAULT nextval('public.rrhh_incapacidades_id_seq'::regclass);


--
-- Name: rrhh_movimientos_laborales id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_movimientos_laborales ALTER COLUMN id SET DEFAULT nextval('public.rrhh_movimientos_laborales_id_seq'::regclass);


--
-- Name: rrhh_permisos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_permisos ALTER COLUMN id SET DEFAULT nextval('public.rrhh_permisos_id_seq'::regclass);


--
-- Name: rrhh_puestos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_puestos ALTER COLUMN id SET DEFAULT nextval('public.rrhh_puestos_id_seq'::regclass);


--
-- Name: rrhh_riesgos_trabajo id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_riesgos_trabajo ALTER COLUMN id SET DEFAULT nextval('public.rrhh_riesgos_trabajo_id_seq'::regclass);


--
-- Name: rrhh_saldos_vacaciones id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_saldos_vacaciones ALTER COLUMN id SET DEFAULT nextval('public.rrhh_saldos_vacaciones_id_seq'::regclass);


--
-- Name: rrhh_turnos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_turnos ALTER COLUMN id SET DEFAULT nextval('public.rrhh_turnos_id_seq'::regclass);


--
-- Name: security_audit_events id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.security_audit_events ALTER COLUMN id SET DEFAULT nextval('public.security_audit_events_id_seq'::regclass);


--
-- Name: sucursales id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sucursales ALTER COLUMN id SET DEFAULT nextval('public.sucursales_id_seq'::regclass);


--
-- Name: suscripcion_adicionales id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripcion_adicionales ALTER COLUMN id SET DEFAULT nextval('public.suscripcion_adicionales_id_seq'::regclass);


--
-- Name: suscripcion_eventos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripcion_eventos ALTER COLUMN id SET DEFAULT nextval('public.suscripcion_eventos_id_seq'::regclass);


--
-- Name: suscripciones id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripciones ALTER COLUMN id SET DEFAULT nextval('public.suscripciones_id_seq'::regclass);


--
-- Name: tenant_settings id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenant_settings ALTER COLUMN id SET DEFAULT nextval('public.tenant_settings_id_seq'::regclass);


--
-- Name: tenants id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenants ALTER COLUMN id SET DEFAULT nextval('public.tenants_id_seq'::regclass);


--
-- Name: urgencias_episodios id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.urgencias_episodios ALTER COLUMN id SET DEFAULT nextval('public.urgencias_episodios_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- Name: agenda_asistentes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_asistentes ALTER COLUMN id SET DEFAULT nextval('salud.agenda_asistentes_id_seq'::regclass);


--
-- Name: agenda_citas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_citas ALTER COLUMN id SET DEFAULT nextval('salud.agenda_citas_id_seq'::regclass);


--
-- Name: agenda_disponibilidades id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_disponibilidades ALTER COLUMN id SET DEFAULT nextval('salud.agenda_disponibilidades_id_seq'::regclass);


--
-- Name: antecedentes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.antecedentes ALTER COLUMN id SET DEFAULT nextval('salud.antecedentes_id_seq'::regclass);


--
-- Name: autorizaciones id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.autorizaciones ALTER COLUMN id SET DEFAULT nextval('salud.autorizaciones_id_seq'::regclass);


--
-- Name: certificados_profesionales id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.certificados_profesionales ALTER COLUMN id SET DEFAULT nextval('salud.certificados_profesionales_id_seq'::regclass);


--
-- Name: checador_correcciones id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_correcciones ALTER COLUMN id SET DEFAULT nextval('salud.checador_correcciones_id_seq'::regclass);


--
-- Name: checador_dispositivos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_dispositivos ALTER COLUMN id SET DEFAULT nextval('salud.checador_dispositivos_id_seq'::regclass);


--
-- Name: checador_horas_extra id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_horas_extra ALTER COLUMN id SET DEFAULT nextval('salud.checador_horas_extra_id_seq'::regclass);


--
-- Name: checador_marcajes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_marcajes ALTER COLUMN id SET DEFAULT nextval('salud.checador_marcajes_id_seq'::regclass);


--
-- Name: cie10_catalog id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cie10_catalog ALTER COLUMN id SET DEFAULT nextval('salud.cie10_catalog_id_seq'::regclass);


--
-- Name: citas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.citas ALTER COLUMN id SET DEFAULT nextval('salud.citas_id_seq'::regclass);


--
-- Name: cobros id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros ALTER COLUMN id SET DEFAULT nextval('salud.cobros_id_seq'::regclass);


--
-- Name: comisiones_bancarias id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.comisiones_bancarias ALTER COLUMN id SET DEFAULT nextval('salud.comisiones_bancarias_id_seq'::regclass);


--
-- Name: compras_orden_items id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_orden_items ALTER COLUMN id SET DEFAULT nextval('salud.compras_orden_items_id_seq'::regclass);


--
-- Name: compras_ordenes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_ordenes ALTER COLUMN id SET DEFAULT nextval('salud.compras_ordenes_id_seq'::regclass);


--
-- Name: compras_proveedores id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_proveedores ALTER COLUMN id SET DEFAULT nextval('salud.compras_proveedores_id_seq'::regclass);


--
-- Name: compras_usuario_almacenes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_usuario_almacenes ALTER COLUMN id SET DEFAULT nextval('salud.compras_usuario_almacenes_id_seq'::regclass);


--
-- Name: consentimientos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consentimientos ALTER COLUMN id SET DEFAULT nextval('salud.consentimientos_id_seq'::regclass);


--
-- Name: consultas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultas ALTER COLUMN id SET DEFAULT nextval('salud.consultas_id_seq'::regclass);


--
-- Name: consultorios id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultorios ALTER COLUMN id SET DEFAULT nextval('salud.consultorios_id_seq'::regclass);


--
-- Name: cotizacion_pagos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_pagos ALTER COLUMN id SET DEFAULT nextval('salud.cotizacion_pagos_id_seq'::regclass);


--
-- Name: cotizacion_partidas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_partidas ALTER COLUMN id SET DEFAULT nextval('salud.cotizacion_partidas_id_seq'::regclass);


--
-- Name: cotizaciones id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizaciones ALTER COLUMN id SET DEFAULT nextval('salud.cotizaciones_id_seq'::regclass);


--
-- Name: dgis_lotes_exportacion id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.dgis_lotes_exportacion ALTER COLUMN id SET DEFAULT nextval('salud.dgis_lotes_exportacion_id_seq'::regclass);


--
-- Name: diagnosticos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.diagnosticos ALTER COLUMN id SET DEFAULT nextval('salud.diagnosticos_id_seq'::regclass);


--
-- Name: documentos_intercambio id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.documentos_intercambio ALTER COLUMN id SET DEFAULT nextval('salud.documentos_intercambio_id_seq'::regclass);


--
-- Name: ece_audit_logs id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.ece_audit_logs ALTER COLUMN id SET DEFAULT nextval('salud.ece_audit_logs_id_seq'::regclass);


--
-- Name: encuentros_clinicos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos ALTER COLUMN id SET DEFAULT nextval('salud.encuentros_clinicos_id_seq'::regclass);


--
-- Name: enfermeros id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enfermeros ALTER COLUMN id SET DEFAULT nextval('salud.enfermeros_id_seq'::regclass);


--
-- Name: enmiendas_clinicas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enmiendas_clinicas ALTER COLUMN id SET DEFAULT nextval('salud.enmiendas_clinicas_id_seq'::regclass);


--
-- Name: espacio_tipos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.espacio_tipos ALTER COLUMN id SET DEFAULT nextval('salud.espacio_tipos_id_seq'::regclass);


--
-- Name: especialidad_guia_dgis id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.especialidad_guia_dgis ALTER COLUMN id SET DEFAULT nextval('salud.especialidad_guia_dgis_id_seq'::regclass);


--
-- Name: especialidades_medicas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.especialidades_medicas ALTER COLUMN id SET DEFAULT nextval('salud.especialidades_medicas_id_seq'::regclass);


--
-- Name: evaluaciones_especializadas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.evaluaciones_especializadas ALTER COLUMN id SET DEFAULT nextval('salud.evaluaciones_especializadas_id_seq'::regclass);


--
-- Name: farmacia_almacen_tipos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacen_tipos ALTER COLUMN id SET DEFAULT nextval('salud.farmacia_almacen_tipos_id_seq'::regclass);


--
-- Name: farmacia_almacenes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacenes ALTER COLUMN id SET DEFAULT nextval('salud.farmacia_almacenes_id_seq'::regclass);


--
-- Name: farmacia_movimientos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos ALTER COLUMN id SET DEFAULT nextval('salud.farmacia_movimientos_id_seq'::regclass);


--
-- Name: farmacia_solicitud_partidas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitud_partidas ALTER COLUMN id SET DEFAULT nextval('salud.farmacia_solicitud_partidas_id_seq'::regclass);


--
-- Name: farmacia_solicitudes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes ALTER COLUMN id SET DEFAULT nextval('salud.farmacia_solicitudes_id_seq'::regclass);


--
-- Name: firmas_avanzadas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.firmas_avanzadas ALTER COLUMN id SET DEFAULT nextval('salud.firmas_avanzadas_id_seq'::regclass);


--
-- Name: hospital_cuidados id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.hospital_cuidados ALTER COLUMN id SET DEFAULT nextval('salud.hospital_cuidados_id_seq'::regclass);


--
-- Name: interconsultas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.interconsultas ALTER COLUMN id SET DEFAULT nextval('salud.interconsultas_id_seq'::regclass);


--
-- Name: lab_convenios id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_convenios ALTER COLUMN id SET DEFAULT nextval('salud.lab_convenios_id_seq'::regclass);


--
-- Name: lab_estudios id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_estudios ALTER COLUMN id SET DEFAULT nextval('salud.lab_estudios_id_seq'::regclass);


--
-- Name: lab_muestras id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras ALTER COLUMN id SET DEFAULT nextval('salud.lab_muestras_id_seq'::regclass);


--
-- Name: lab_orden_partidas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_orden_partidas ALTER COLUMN id SET DEFAULT nextval('salud.lab_orden_partidas_id_seq'::regclass);


--
-- Name: lab_ordenes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes ALTER COLUMN id SET DEFAULT nextval('salud.lab_ordenes_id_seq'::regclass);


--
-- Name: lab_proveedores id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_proveedores ALTER COLUMN id SET DEFAULT nextval('salud.lab_proveedores_id_seq'::regclass);


--
-- Name: liquidaciones_honorarios id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.liquidaciones_honorarios ALTER COLUMN id SET DEFAULT nextval('salud.liquidaciones_honorarios_id_seq'::regclass);


--
-- Name: lotes_medicamentos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lotes_medicamentos ALTER COLUMN id SET DEFAULT nextval('salud.lotes_medicamentos_id_seq'::regclass);


--
-- Name: medicamento_categorias id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicamento_categorias ALTER COLUMN id SET DEFAULT nextval('salud.medicamento_categorias_id_seq'::regclass);


--
-- Name: medicamentos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicamentos ALTER COLUMN id SET DEFAULT nextval('salud.medicamentos_id_seq'::regclass);


--
-- Name: medicos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicos ALTER COLUMN id SET DEFAULT nextval('salud.medicos_id_seq'::regclass);


--
-- Name: notas_clinicas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.notas_clinicas ALTER COLUMN id SET DEFAULT nextval('salud.notas_clinicas_id_seq'::regclass);


--
-- Name: pacientes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pacientes ALTER COLUMN id SET DEFAULT nextval('salud.pacientes_id_seq'::regclass);


--
-- Name: paquete_partidas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquete_partidas ALTER COLUMN id SET DEFAULT nextval('salud.paquete_partidas_id_seq'::regclass);


--
-- Name: paquetes id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquetes ALTER COLUMN id SET DEFAULT nextval('salud.paquetes_id_seq'::regclass);


--
-- Name: perfil_documento_tipos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documento_tipos ALTER COLUMN id SET DEFAULT nextval('salud.perfil_documento_tipos_id_seq'::regclass);


--
-- Name: perfil_documentos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documentos ALTER COLUMN id SET DEFAULT nextval('salud.perfil_documentos_id_seq'::regclass);


--
-- Name: perfiles_profesionales id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_profesionales ALTER COLUMN id SET DEFAULT nextval('salud.perfiles_profesionales_id_seq'::regclass);


--
-- Name: perfiles_solicitud id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_solicitud ALTER COLUMN id SET DEFAULT nextval('salud.perfiles_solicitud_id_seq'::regclass);


--
-- Name: pos_devolucion_partidas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devolucion_partidas ALTER COLUMN id SET DEFAULT nextval('salud.pos_devolucion_partidas_id_seq'::regclass);


--
-- Name: pos_devoluciones id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devoluciones ALTER COLUMN id SET DEFAULT nextval('salud.pos_devoluciones_id_seq'::regclass);


--
-- Name: pos_turnos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_turnos ALTER COLUMN id SET DEFAULT nextval('salud.pos_turnos_id_seq'::regclass);


--
-- Name: pos_venta_partidas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_venta_partidas ALTER COLUMN id SET DEFAULT nextval('salud.pos_venta_partidas_id_seq'::regclass);


--
-- Name: pos_ventas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas ALTER COLUMN id SET DEFAULT nextval('salud.pos_ventas_id_seq'::regclass);


--
-- Name: receta_medicamento id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_medicamento ALTER COLUMN id SET DEFAULT nextval('salud.receta_medicamento_id_seq'::regclass);


--
-- Name: recetas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recetas ALTER COLUMN id SET DEFAULT nextval('salud.recetas_id_seq'::regclass);


--
-- Name: recurso_asignaciones id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recurso_asignaciones ALTER COLUMN id SET DEFAULT nextval('salud.recurso_asignaciones_id_seq'::regclass);


--
-- Name: revisiones_juridicas id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.revisiones_juridicas ALTER COLUMN id SET DEFAULT nextval('salud.revisiones_juridicas_id_seq'::regclass);


--
-- Name: sellos_tiempo_clinicos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.sellos_tiempo_clinicos ALTER COLUMN id SET DEFAULT nextval('salud.sellos_tiempo_clinicos_id_seq'::regclass);


--
-- Name: servicio_insumos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_insumos ALTER COLUMN id SET DEFAULT nextval('salud.servicio_insumos_id_seq'::regclass);


--
-- Name: servicio_precios id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_precios ALTER COLUMN id SET DEFAULT nextval('salud.servicio_precios_id_seq'::regclass);


--
-- Name: servicio_tipos id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_tipos ALTER COLUMN id SET DEFAULT nextval('salud.servicio_tipos_id_seq'::regclass);


--
-- Name: servicios id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicios ALTER COLUMN id SET DEFAULT nextval('salud.servicios_id_seq'::regclass);


--
-- Name: signos_vitales id; Type: DEFAULT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.signos_vitales ALTER COLUMN id SET DEFAULT nextval('salud.signos_vitales_id_seq'::regclass);


--
-- Name: access_exceptions id; Type: DEFAULT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.access_exceptions ALTER COLUMN id SET DEFAULT nextval('security.access_exceptions_id_seq'::regclass);


--
-- Name: break_glass_accesses id; Type: DEFAULT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.break_glass_accesses ALTER COLUMN id SET DEFAULT nextval('security.break_glass_accesses_id_seq'::regclass);


--
-- Name: data_access_log id; Type: DEFAULT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_access_log ALTER COLUMN id SET DEFAULT nextval('security.data_access_log_id_seq'::regclass);


--
-- Name: data_exports id; Type: DEFAULT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_exports ALTER COLUMN id SET DEFAULT nextval('security.data_exports_id_seq'::regclass);


--
-- Name: query_policies id; Type: DEFAULT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.query_policies ALTER COLUMN id SET DEFAULT nextval('security.query_policies_id_seq'::regclass);


--
-- Name: registered_devices id; Type: DEFAULT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.registered_devices ALTER COLUMN id SET DEFAULT nextval('security.registered_devices_id_seq'::regclass);


--
-- Name: tenant_access_policies id; Type: DEFAULT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.tenant_access_policies ALTER COLUMN id SET DEFAULT nextval('security.tenant_access_policies_id_seq'::regclass);


--
-- Name: cie9mc_procedimientos catalogos_cie9mc_procedimientos_clave_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.cie9mc_procedimientos
    ADD CONSTRAINT catalogos_cie9mc_procedimientos_clave_unique UNIQUE (clave);


--
-- Name: cif_discapacidad catalogos_cif_discapacidad_clave_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.cif_discapacidad
    ADD CONSTRAINT catalogos_cif_discapacidad_clave_unique UNIQUE (clave);


--
-- Name: codigos_postales catalogos_codigos_postales_codigo_postal_asentamiento_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.codigos_postales
    ADD CONSTRAINT catalogos_codigos_postales_codigo_postal_asentamiento_unique UNIQUE (codigo_postal, asentamiento);


--
-- Name: dgis_catalogos_generales catalogos_dgis_catalogos_generales_tipo_clave_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.dgis_catalogos_generales
    ADD CONSTRAINT catalogos_dgis_catalogos_generales_tipo_clave_unique UNIQUE (tipo, clave);


--
-- Name: establecimientos_clues catalogos_establecimientos_clues_clues_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.establecimientos_clues
    ADD CONSTRAINT catalogos_establecimientos_clues_clues_unique UNIQUE (clues);


--
-- Name: formacion_academica catalogos_formacion_academica_clave_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.formacion_academica
    ADD CONSTRAINT catalogos_formacion_academica_clave_unique UNIQUE (clave);


--
-- Name: lenguas_indigenas catalogos_lenguas_indigenas_clave_lengua_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.lenguas_indigenas
    ADD CONSTRAINT catalogos_lenguas_indigenas_clave_lengua_unique UNIQUE (clave_lengua);


--
-- Name: localidades catalogos_localidades_cvegeo_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.localidades
    ADD CONSTRAINT catalogos_localidades_cvegeo_unique UNIQUE (cvegeo);


--
-- Name: municipios catalogos_municipios_cvegeo_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.municipios
    ADD CONSTRAINT catalogos_municipios_cvegeo_unique UNIQUE (cvegeo);


--
-- Name: nacionalidades catalogos_nacionalidades_clave_nacionalidad_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.nacionalidades
    ADD CONSTRAINT catalogos_nacionalidades_clave_nacionalidad_unique UNIQUE (clave_nacionalidad);


--
-- Name: religiones catalogos_religiones_clave_religion_unique; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.religiones
    ADD CONSTRAINT catalogos_religiones_clave_religion_unique UNIQUE (clave_religion);


--
-- Name: cie9mc_procedimientos cie9mc_procedimientos_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.cie9mc_procedimientos
    ADD CONSTRAINT cie9mc_procedimientos_pkey PRIMARY KEY (id);


--
-- Name: cif_discapacidad cif_discapacidad_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.cif_discapacidad
    ADD CONSTRAINT cif_discapacidad_pkey PRIMARY KEY (id);


--
-- Name: codigos_postales codigos_postales_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.codigos_postales
    ADD CONSTRAINT codigos_postales_pkey PRIMARY KEY (id);


--
-- Name: dgis_catalogos_generales dgis_catalogos_generales_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.dgis_catalogos_generales
    ADD CONSTRAINT dgis_catalogos_generales_pkey PRIMARY KEY (id);


--
-- Name: entidades_federativas entidades_federativas_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.entidades_federativas
    ADD CONSTRAINT entidades_federativas_pkey PRIMARY KEY (clave);


--
-- Name: establecimientos_clues establecimientos_clues_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.establecimientos_clues
    ADD CONSTRAINT establecimientos_clues_pkey PRIMARY KEY (id);


--
-- Name: formacion_academica formacion_academica_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.formacion_academica
    ADD CONSTRAINT formacion_academica_pkey PRIMARY KEY (id);


--
-- Name: lenguas_indigenas lenguas_indigenas_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.lenguas_indigenas
    ADD CONSTRAINT lenguas_indigenas_pkey PRIMARY KEY (id);


--
-- Name: localidades localidades_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.localidades
    ADD CONSTRAINT localidades_pkey PRIMARY KEY (id);


--
-- Name: municipios municipios_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.municipios
    ADD CONSTRAINT municipios_pkey PRIMARY KEY (id);


--
-- Name: nacionalidades nacionalidades_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.nacionalidades
    ADD CONSTRAINT nacionalidades_pkey PRIMARY KEY (id);


--
-- Name: religiones religiones_pkey; Type: CONSTRAINT; Schema: catalogos; Owner: -
--

ALTER TABLE ONLY catalogos.religiones
    ADD CONSTRAINT religiones_pkey PRIMARY KEY (id);


--
-- Name: almacen_categorias almacen_categorias_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_categorias
    ADD CONSTRAINT almacen_categorias_pkey PRIMARY KEY (id);


--
-- Name: almacen_general_existencias almacen_general_existencias_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_existencias
    ADD CONSTRAINT almacen_general_existencias_pkey PRIMARY KEY (id);


--
-- Name: almacen_general_movimientos almacen_general_movimientos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_movimientos
    ADD CONSTRAINT almacen_general_movimientos_pkey PRIMARY KEY (id);


--
-- Name: articulos_generales articulos_generales_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.articulos_generales
    ADD CONSTRAINT articulos_generales_pkey PRIMARY KEY (id);


--
-- Name: cache_locks cache_locks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cache_locks
    ADD CONSTRAINT cache_locks_pkey PRIMARY KEY (key);


--
-- Name: cache cache_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cache
    ADD CONSTRAINT cache_pkey PRIMARY KEY (key);


--
-- Name: catalogo_unidades_medida catalogo_unidades_medida_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.catalogo_unidades_medida
    ADD CONSTRAINT catalogo_unidades_medida_pkey PRIMARY KEY (id);


--
-- Name: cliente_documentos cliente_documentos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cliente_documentos
    ADD CONSTRAINT cliente_documentos_pkey PRIMARY KEY (id);


--
-- Name: clientes clientes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clientes
    ADD CONSTRAINT clientes_pkey PRIMARY KEY (id);


--
-- Name: clientes clientes_rfc_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clientes
    ADD CONSTRAINT clientes_rfc_unique UNIQUE (rfc);


--
-- Name: cuenta_movimientos cuenta_movimientos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_movimientos
    ADD CONSTRAINT cuenta_movimientos_pkey PRIMARY KEY (id);


--
-- Name: cuenta_pagos cuenta_pagos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_pagos
    ADD CONSTRAINT cuenta_pagos_pkey PRIMARY KEY (id);


--
-- Name: cuentas_paciente cuentas_paciente_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuentas_paciente
    ADD CONSTRAINT cuentas_paciente_pkey PRIMARY KEY (id);


--
-- Name: diagnostico_ordenes diagnostico_ordenes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_ordenes
    ADD CONSTRAINT diagnostico_ordenes_pkey PRIMARY KEY (id);


--
-- Name: diagnostico_resultados diagnostico_resultados_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_resultados
    ADD CONSTRAINT diagnostico_resultados_pkey PRIMARY KEY (id);


--
-- Name: facturacion_comprobantes facturacion_comprobantes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_comprobantes
    ADD CONSTRAINT facturacion_comprobantes_pkey PRIMARY KEY (id);


--
-- Name: facturacion_comprobantes facturacion_comprobantes_tenant_id_idempotency_key_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_comprobantes
    ADD CONSTRAINT facturacion_comprobantes_tenant_id_idempotency_key_unique UNIQUE (tenant_id, idempotency_key);


--
-- Name: facturacion_csd facturacion_csd_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_csd
    ADD CONSTRAINT facturacion_csd_pkey PRIMARY KEY (id);


--
-- Name: failed_jobs failed_jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs
    ADD CONSTRAINT failed_jobs_pkey PRIMARY KEY (id);


--
-- Name: failed_jobs failed_jobs_uuid_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs
    ADD CONSTRAINT failed_jobs_uuid_unique UNIQUE (uuid);


--
-- Name: gobierno_acciones_correctivas gobierno_acciones_correctivas_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_acciones_correctivas
    ADD CONSTRAINT gobierno_acciones_correctivas_pkey PRIMARY KEY (id);


--
-- Name: gobierno_evidencias gobierno_evidencias_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_evidencias
    ADD CONSTRAINT gobierno_evidencias_pkey PRIMARY KEY (id);


--
-- Name: gobierno_registros gobierno_registros_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_registros
    ADD CONSTRAINT gobierno_registros_pkey PRIMARY KEY (id);


--
-- Name: hospital_admisiones hospital_admisiones_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_admisiones
    ADD CONSTRAINT hospital_admisiones_pkey PRIMARY KEY (id);


--
-- Name: hospital_camas hospital_camas_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_camas
    ADD CONSTRAINT hospital_camas_pkey PRIMARY KEY (id);


--
-- Name: hospital_traslados hospital_traslados_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_traslados
    ADD CONSTRAINT hospital_traslados_pkey PRIMARY KEY (id);


--
-- Name: integracion_eventos integracion_eventos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.integracion_eventos
    ADD CONSTRAINT integracion_eventos_pkey PRIMARY KEY (id);


--
-- Name: job_batches job_batches_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.job_batches
    ADD CONSTRAINT job_batches_pkey PRIMARY KEY (id);


--
-- Name: jobs jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs
    ADD CONSTRAINT jobs_pkey PRIMARY KEY (id);


--
-- Name: licencia_historial licencia_historial_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencia_historial
    ADD CONSTRAINT licencia_historial_pkey PRIMARY KEY (id);


--
-- Name: licencias licencias_codigo_licencia_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencias
    ADD CONSTRAINT licencias_codigo_licencia_unique UNIQUE (codigo_licencia);


--
-- Name: licencias licencias_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencias
    ADD CONSTRAINT licencias_pkey PRIMARY KEY (id);


--
-- Name: modulo_plan modulo_plan_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulo_plan
    ADD CONSTRAINT modulo_plan_pkey PRIMARY KEY (id);


--
-- Name: modulo_tenant modulo_tenant_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulo_tenant
    ADD CONSTRAINT modulo_tenant_pkey PRIMARY KEY (id);


--
-- Name: modulos modulos_nombre_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulos
    ADD CONSTRAINT modulos_nombre_unique UNIQUE (nombre);


--
-- Name: modulos modulos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulos
    ADD CONSTRAINT modulos_pkey PRIMARY KEY (id);


--
-- Name: modulos modulos_slug_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulos
    ADD CONSTRAINT modulos_slug_unique UNIQUE (slug);


--
-- Name: nomina_conceptos nomina_conceptos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_conceptos
    ADD CONSTRAINT nomina_conceptos_pkey PRIMARY KEY (id);


--
-- Name: nomina_corridas nomina_corridas_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_corridas
    ADD CONSTRAINT nomina_corridas_pkey PRIMARY KEY (id);


--
-- Name: nomina_documentos nomina_documentos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_documentos
    ADD CONSTRAINT nomina_documentos_pkey PRIMARY KEY (id);


--
-- Name: nomina_partidas nomina_partidas_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_partidas
    ADD CONSTRAINT nomina_partidas_pkey PRIMARY KEY (id);


--
-- Name: nomina_periodos nomina_periodos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_periodos
    ADD CONSTRAINT nomina_periodos_pkey PRIMARY KEY (id);


--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);


--
-- Name: password_reset_tokens password_reset_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.password_reset_tokens
    ADD CONSTRAINT password_reset_tokens_pkey PRIMARY KEY (email);


--
-- Name: permisos_temporales permisos_temporales_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permisos_temporales
    ADD CONSTRAINT permisos_temporales_pkey PRIMARY KEY (id);


--
-- Name: permissions permissions_name_guard_name_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_name_guard_name_unique UNIQUE (name, guard_name);


--
-- Name: permissions permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_pkey PRIMARY KEY (id);


--
-- Name: personal_access_tokens personal_access_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_access_tokens
    ADD CONSTRAINT personal_access_tokens_pkey PRIMARY KEY (id);


--
-- Name: personal_access_tokens personal_access_tokens_token_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_access_tokens
    ADD CONSTRAINT personal_access_tokens_token_unique UNIQUE (token);


--
-- Name: planes planes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.planes
    ADD CONSTRAINT planes_pkey PRIMARY KEY (id);


--
-- Name: platform_backups platform_backups_filename_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_backups
    ADD CONSTRAINT platform_backups_filename_unique UNIQUE (filename);


--
-- Name: platform_backups platform_backups_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_backups
    ADD CONSTRAINT platform_backups_pkey PRIMARY KEY (id);


--
-- Name: platform_mail_settings platform_mail_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_mail_settings
    ADD CONSTRAINT platform_mail_settings_pkey PRIMARY KEY (id);


--
-- Name: almacen_general_movimientos public_almacen_general_movimientos_movimiento_hash_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_movimientos
    ADD CONSTRAINT public_almacen_general_movimientos_movimiento_hash_unique UNIQUE (movimiento_hash);


--
-- Name: articulos_generales public_articulos_generales_tenant_id_clave_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.articulos_generales
    ADD CONSTRAINT public_articulos_generales_tenant_id_clave_unique UNIQUE (tenant_id, clave);


--
-- Name: hospital_camas public_hospital_camas_tenant_id_codigo_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_camas
    ADD CONSTRAINT public_hospital_camas_tenant_id_codigo_unique UNIQUE (tenant_id, codigo);


--
-- Name: nomina_conceptos public_nomina_conceptos_tenant_id_clave_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_conceptos
    ADD CONSTRAINT public_nomina_conceptos_tenant_id_clave_unique UNIQUE (tenant_id, clave);


--
-- Name: planes public_planes_slug_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.planes
    ADD CONSTRAINT public_planes_slug_unique UNIQUE (slug);


--
-- Name: rrhh_asistencias public_rrhh_asistencias_tenant_id_empleado_id_fecha_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_asistencias
    ADD CONSTRAINT public_rrhh_asistencias_tenant_id_empleado_id_fecha_unique UNIQUE (tenant_id, empleado_id, fecha);


--
-- Name: rrhh_empleados public_rrhh_empleados_curp_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados
    ADD CONSTRAINT public_rrhh_empleados_curp_unique UNIQUE (curp);


--
-- Name: rrhh_empleados public_rrhh_empleados_rfc_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados
    ADD CONSTRAINT public_rrhh_empleados_rfc_unique UNIQUE (rfc);


--
-- Name: rrhh_saldos_vacaciones public_rrhh_saldos_vacaciones_tenant_id_empleado_id_anio_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_saldos_vacaciones
    ADD CONSTRAINT public_rrhh_saldos_vacaciones_tenant_id_empleado_id_anio_unique UNIQUE (tenant_id, empleado_id, anio);


--
-- Name: rrhh_turnos public_rrhh_turnos_tenant_id_nombre_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_turnos
    ADD CONSTRAINT public_rrhh_turnos_tenant_id_nombre_unique UNIQUE (tenant_id, nombre);


--
-- Name: quirofano_casos quirofano_casos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.quirofano_casos
    ADD CONSTRAINT quirofano_casos_pkey PRIMARY KEY (id);


--
-- Name: role_has_permissions role_has_permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_has_permissions
    ADD CONSTRAINT role_has_permissions_pkey PRIMARY KEY (permission_id, role_id);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: rrhh_acciones_riesgo rrhh_acciones_riesgo_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_acciones_riesgo
    ADD CONSTRAINT rrhh_acciones_riesgo_pkey PRIMARY KEY (id);


--
-- Name: rrhh_asistencias rrhh_asistencias_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_asistencias
    ADD CONSTRAINT rrhh_asistencias_pkey PRIMARY KEY (id);


--
-- Name: rrhh_contratos rrhh_contratos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_contratos
    ADD CONSTRAINT rrhh_contratos_pkey PRIMARY KEY (id);


--
-- Name: rrhh_cuentas_bancarias rrhh_cuentas_bancarias_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_cuentas_bancarias
    ADD CONSTRAINT rrhh_cuentas_bancarias_pkey PRIMARY KEY (id);


--
-- Name: rrhh_departamentos rrhh_departamentos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_departamentos
    ADD CONSTRAINT rrhh_departamentos_pkey PRIMARY KEY (id);


--
-- Name: rrhh_documentos rrhh_documentos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_documentos
    ADD CONSTRAINT rrhh_documentos_pkey PRIMARY KEY (id);


--
-- Name: rrhh_empleados rrhh_empleados_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados
    ADD CONSTRAINT rrhh_empleados_pkey PRIMARY KEY (id);


--
-- Name: rrhh_incapacidades rrhh_incapacidades_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_incapacidades
    ADD CONSTRAINT rrhh_incapacidades_pkey PRIMARY KEY (id);


--
-- Name: rrhh_movimientos_laborales rrhh_movimientos_laborales_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_movimientos_laborales
    ADD CONSTRAINT rrhh_movimientos_laborales_pkey PRIMARY KEY (id);


--
-- Name: rrhh_permisos rrhh_permisos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_permisos
    ADD CONSTRAINT rrhh_permisos_pkey PRIMARY KEY (id);


--
-- Name: rrhh_puestos rrhh_puestos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_puestos
    ADD CONSTRAINT rrhh_puestos_pkey PRIMARY KEY (id);


--
-- Name: rrhh_riesgos_trabajo rrhh_riesgos_trabajo_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_riesgos_trabajo
    ADD CONSTRAINT rrhh_riesgos_trabajo_pkey PRIMARY KEY (id);


--
-- Name: rrhh_saldos_vacaciones rrhh_saldos_vacaciones_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_saldos_vacaciones
    ADD CONSTRAINT rrhh_saldos_vacaciones_pkey PRIMARY KEY (id);


--
-- Name: rrhh_turnos rrhh_turnos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_turnos
    ADD CONSTRAINT rrhh_turnos_pkey PRIMARY KEY (id);


--
-- Name: security_audit_events security_audit_events_event_uuid_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.security_audit_events
    ADD CONSTRAINT security_audit_events_event_uuid_unique UNIQUE (event_uuid);


--
-- Name: security_audit_events security_audit_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.security_audit_events
    ADD CONSTRAINT security_audit_events_pkey PRIMARY KEY (id);


--
-- Name: sessions sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);


--
-- Name: sucursales sucursales_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sucursales
    ADD CONSTRAINT sucursales_pkey PRIMARY KEY (id);


--
-- Name: suscripcion_adicionales suscripcion_adicionales_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripcion_adicionales
    ADD CONSTRAINT suscripcion_adicionales_pkey PRIMARY KEY (id);


--
-- Name: suscripcion_eventos suscripcion_eventos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripcion_eventos
    ADD CONSTRAINT suscripcion_eventos_pkey PRIMARY KEY (id);


--
-- Name: suscripciones suscripciones_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripciones
    ADD CONSTRAINT suscripciones_pkey PRIMARY KEY (id);


--
-- Name: tenant_settings tenant_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenant_settings
    ADD CONSTRAINT tenant_settings_pkey PRIMARY KEY (id);


--
-- Name: tenant_settings tenant_settings_tenant_id_sucursal_id_key_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenant_settings
    ADD CONSTRAINT tenant_settings_tenant_id_sucursal_id_key_unique UNIQUE (tenant_id, sucursal_id, key);


--
-- Name: tenants tenants_email_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenants
    ADD CONSTRAINT tenants_email_unique UNIQUE (email);


--
-- Name: tenants tenants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenants
    ADD CONSTRAINT tenants_pkey PRIMARY KEY (id);


--
-- Name: tenants tenants_rfc_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenants
    ADD CONSTRAINT tenants_rfc_unique UNIQUE (rfc);


--
-- Name: urgencias_episodios urgencias_episodios_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.urgencias_episodios
    ADD CONSTRAINT urgencias_episodios_pkey PRIMARY KEY (id);


--
-- Name: users users_email_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_unique UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: agenda_asistentes agenda_asistentes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_asistentes
    ADD CONSTRAINT agenda_asistentes_pkey PRIMARY KEY (id);


--
-- Name: agenda_citas agenda_citas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_citas
    ADD CONSTRAINT agenda_citas_pkey PRIMARY KEY (id);


--
-- Name: agenda_disponibilidades agenda_disponibilidades_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_disponibilidades
    ADD CONSTRAINT agenda_disponibilidades_pkey PRIMARY KEY (id);


--
-- Name: antecedentes antecedentes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.antecedentes
    ADD CONSTRAINT antecedentes_pkey PRIMARY KEY (id);


--
-- Name: autorizaciones autorizaciones_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.autorizaciones
    ADD CONSTRAINT autorizaciones_pkey PRIMARY KEY (id);


--
-- Name: certificados_profesionales certificados_profesionales_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.certificados_profesionales
    ADD CONSTRAINT certificados_profesionales_pkey PRIMARY KEY (id);


--
-- Name: checador_correcciones checador_correcciones_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_correcciones
    ADD CONSTRAINT checador_correcciones_pkey PRIMARY KEY (id);


--
-- Name: checador_dispositivos checador_dispositivos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_dispositivos
    ADD CONSTRAINT checador_dispositivos_pkey PRIMARY KEY (id);


--
-- Name: checador_horas_extra checador_horas_extra_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_horas_extra
    ADD CONSTRAINT checador_horas_extra_pkey PRIMARY KEY (id);


--
-- Name: checador_marcajes checador_marcajes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_marcajes
    ADD CONSTRAINT checador_marcajes_pkey PRIMARY KEY (id);


--
-- Name: cie10_catalog cie10_catalog_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cie10_catalog
    ADD CONSTRAINT cie10_catalog_pkey PRIMARY KEY (id);


--
-- Name: citas citas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.citas
    ADD CONSTRAINT citas_pkey PRIMARY KEY (id);


--
-- Name: clinic_connections clinic_connections_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_connections
    ADD CONSTRAINT clinic_connections_pkey PRIMARY KEY (id);


--
-- Name: clinic_messages clinic_messages_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_messages
    ADD CONSTRAINT clinic_messages_pkey PRIMARY KEY (id);


--
-- Name: clinic_print_jobs clinic_print_jobs_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_print_jobs
    ADD CONSTRAINT clinic_print_jobs_pkey PRIMARY KEY (id);


--
-- Name: clinic_printers clinic_printers_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_printers
    ADD CONSTRAINT clinic_printers_pkey PRIMARY KEY (id);


--
-- Name: clinical_archives clinical_archives_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinical_archives
    ADD CONSTRAINT clinical_archives_pkey PRIMARY KEY (id);


--
-- Name: cobros cobros_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros
    ADD CONSTRAINT cobros_pkey PRIMARY KEY (id);


--
-- Name: comisiones_bancarias comisiones_bancarias_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.comisiones_bancarias
    ADD CONSTRAINT comisiones_bancarias_pkey PRIMARY KEY (id);


--
-- Name: compras_orden_items compras_orden_items_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_orden_items
    ADD CONSTRAINT compras_orden_items_pkey PRIMARY KEY (id);


--
-- Name: compras_ordenes compras_ordenes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_ordenes
    ADD CONSTRAINT compras_ordenes_pkey PRIMARY KEY (id);


--
-- Name: compras_proveedores compras_proveedores_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_proveedores
    ADD CONSTRAINT compras_proveedores_pkey PRIMARY KEY (id);


--
-- Name: compras_usuario_almacenes compras_usuario_almacenes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_usuario_almacenes
    ADD CONSTRAINT compras_usuario_almacenes_pkey PRIMARY KEY (id);


--
-- Name: consentimientos consentimientos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consentimientos
    ADD CONSTRAINT consentimientos_pkey PRIMARY KEY (id);


--
-- Name: consultas consultas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultas
    ADD CONSTRAINT consultas_pkey PRIMARY KEY (id);


--
-- Name: consultorios consultorios_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultorios
    ADD CONSTRAINT consultorios_pkey PRIMARY KEY (id);


--
-- Name: cotizacion_pagos cotizacion_pagos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_pagos
    ADD CONSTRAINT cotizacion_pagos_pkey PRIMARY KEY (id);


--
-- Name: cotizacion_partidas cotizacion_partidas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_partidas
    ADD CONSTRAINT cotizacion_partidas_pkey PRIMARY KEY (id);


--
-- Name: cotizaciones cotizaciones_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizaciones
    ADD CONSTRAINT cotizaciones_pkey PRIMARY KEY (id);


--
-- Name: dgis_lotes_exportacion dgis_lotes_exportacion_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.dgis_lotes_exportacion
    ADD CONSTRAINT dgis_lotes_exportacion_pkey PRIMARY KEY (id);


--
-- Name: diagnosticos diagnosticos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.diagnosticos
    ADD CONSTRAINT diagnosticos_pkey PRIMARY KEY (id);


--
-- Name: documentos_intercambio documentos_intercambio_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.documentos_intercambio
    ADD CONSTRAINT documentos_intercambio_pkey PRIMARY KEY (id);


--
-- Name: ece_audit_logs ece_audit_logs_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.ece_audit_logs
    ADD CONSTRAINT ece_audit_logs_pkey PRIMARY KEY (id);


--
-- Name: edge_devices edge_devices_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.edge_devices
    ADD CONSTRAINT edge_devices_pkey PRIMARY KEY (id);


--
-- Name: edge_documents edge_documents_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.edge_documents
    ADD CONSTRAINT edge_documents_pkey PRIMARY KEY (id);


--
-- Name: encuentros_clinicos encuentros_clinicos_agenda_cita_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos
    ADD CONSTRAINT encuentros_clinicos_agenda_cita_unique UNIQUE (agenda_cita_id);


--
-- Name: encuentros_clinicos encuentros_clinicos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos
    ADD CONSTRAINT encuentros_clinicos_pkey PRIMARY KEY (id);


--
-- Name: enfermeros enfermeros_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enfermeros
    ADD CONSTRAINT enfermeros_pkey PRIMARY KEY (id);


--
-- Name: enmiendas_clinicas enmiendas_clinicas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enmiendas_clinicas
    ADD CONSTRAINT enmiendas_clinicas_pkey PRIMARY KEY (id);


--
-- Name: espacio_tipos espacio_tipos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.espacio_tipos
    ADD CONSTRAINT espacio_tipos_pkey PRIMARY KEY (id);


--
-- Name: especialidad_guia_dgis especialidad_guia_dgis_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.especialidad_guia_dgis
    ADD CONSTRAINT especialidad_guia_dgis_pkey PRIMARY KEY (id);


--
-- Name: especialidades_medicas especialidades_medicas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.especialidades_medicas
    ADD CONSTRAINT especialidades_medicas_pkey PRIMARY KEY (id);


--
-- Name: evaluaciones_especializadas evaluaciones_especializadas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.evaluaciones_especializadas
    ADD CONSTRAINT evaluaciones_especializadas_pkey PRIMARY KEY (id);


--
-- Name: farmacia_almacen_tipos farmacia_almacen_tipos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacen_tipos
    ADD CONSTRAINT farmacia_almacen_tipos_pkey PRIMARY KEY (id);


--
-- Name: farmacia_almacenes farmacia_almacenes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacenes
    ADD CONSTRAINT farmacia_almacenes_pkey PRIMARY KEY (id);


--
-- Name: farmacia_movimientos farmacia_movimientos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT farmacia_movimientos_pkey PRIMARY KEY (id);


--
-- Name: farmacia_solicitud_partidas farmacia_solicitud_partidas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitud_partidas
    ADD CONSTRAINT farmacia_solicitud_partidas_pkey PRIMARY KEY (id);


--
-- Name: farmacia_solicitudes farmacia_solicitudes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT farmacia_solicitudes_pkey PRIMARY KEY (id);


--
-- Name: firmas_avanzadas firmas_avanzadas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.firmas_avanzadas
    ADD CONSTRAINT firmas_avanzadas_pkey PRIMARY KEY (id);


--
-- Name: hospital_cuidados hospital_cuidados_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.hospital_cuidados
    ADD CONSTRAINT hospital_cuidados_pkey PRIMARY KEY (id);


--
-- Name: interconsultas interconsultas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.interconsultas
    ADD CONSTRAINT interconsultas_pkey PRIMARY KEY (id);


--
-- Name: lab_convenios lab_convenios_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_convenios
    ADD CONSTRAINT lab_convenios_pkey PRIMARY KEY (id);


--
-- Name: lab_estudios lab_estudios_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_estudios
    ADD CONSTRAINT lab_estudios_pkey PRIMARY KEY (id);


--
-- Name: lab_muestras lab_muestras_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT lab_muestras_pkey PRIMARY KEY (id);


--
-- Name: lab_orden_partidas lab_orden_partidas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_orden_partidas
    ADD CONSTRAINT lab_orden_partidas_pkey PRIMARY KEY (id);


--
-- Name: lab_ordenes lab_ordenes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT lab_ordenes_pkey PRIMARY KEY (id);


--
-- Name: lab_proveedores lab_proveedores_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_proveedores
    ADD CONSTRAINT lab_proveedores_pkey PRIMARY KEY (id);


--
-- Name: lab_resultados lab_resultados_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_resultados
    ADD CONSTRAINT lab_resultados_pkey PRIMARY KEY (id);


--
-- Name: liquidaciones_honorarios liquidaciones_honorarios_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.liquidaciones_honorarios
    ADD CONSTRAINT liquidaciones_honorarios_pkey PRIMARY KEY (id);


--
-- Name: lotes_medicamentos lotes_medicamentos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lotes_medicamentos
    ADD CONSTRAINT lotes_medicamentos_pkey PRIMARY KEY (id);


--
-- Name: medicamento_categorias medicamento_categorias_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicamento_categorias
    ADD CONSTRAINT medicamento_categorias_pkey PRIMARY KEY (id);


--
-- Name: medicamentos medicamentos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicamentos
    ADD CONSTRAINT medicamentos_pkey PRIMARY KEY (id);


--
-- Name: medicos medicos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicos
    ADD CONSTRAINT medicos_pkey PRIMARY KEY (id);


--
-- Name: message_consents message_consents_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.message_consents
    ADD CONSTRAINT message_consents_pkey PRIMARY KEY (id);


--
-- Name: notas_clinicas notas_clinicas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.notas_clinicas
    ADD CONSTRAINT notas_clinicas_pkey PRIMARY KEY (id);


--
-- Name: pacientes pacientes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pacientes
    ADD CONSTRAINT pacientes_pkey PRIMARY KEY (id);


--
-- Name: paquete_partidas paquete_partidas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquete_partidas
    ADD CONSTRAINT paquete_partidas_pkey PRIMARY KEY (id);


--
-- Name: paquetes paquetes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquetes
    ADD CONSTRAINT paquetes_pkey PRIMARY KEY (id);


--
-- Name: payment_orders payment_orders_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.payment_orders
    ADD CONSTRAINT payment_orders_pkey PRIMARY KEY (id);


--
-- Name: perfil_documento_tipos perfil_documento_tipos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documento_tipos
    ADD CONSTRAINT perfil_documento_tipos_pkey PRIMARY KEY (id);


--
-- Name: perfil_documentos perfil_documentos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documentos
    ADD CONSTRAINT perfil_documentos_pkey PRIMARY KEY (id);


--
-- Name: perfiles_profesionales perfiles_profesionales_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_profesionales
    ADD CONSTRAINT perfiles_profesionales_pkey PRIMARY KEY (id);


--
-- Name: perfiles_solicitud perfiles_solicitud_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_solicitud
    ADD CONSTRAINT perfiles_solicitud_pkey PRIMARY KEY (id);


--
-- Name: pos_devolucion_partidas pos_devolucion_partidas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devolucion_partidas
    ADD CONSTRAINT pos_devolucion_partidas_pkey PRIMARY KEY (id);


--
-- Name: pos_devoluciones pos_devoluciones_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devoluciones
    ADD CONSTRAINT pos_devoluciones_pkey PRIMARY KEY (id);


--
-- Name: pos_turnos pos_turnos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_turnos
    ADD CONSTRAINT pos_turnos_pkey PRIMARY KEY (id);


--
-- Name: pos_venta_partidas pos_venta_partidas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_venta_partidas
    ADD CONSTRAINT pos_venta_partidas_pkey PRIMARY KEY (id);


--
-- Name: pos_ventas pos_ventas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT pos_ventas_pkey PRIMARY KEY (id);


--
-- Name: print_agents print_agents_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.print_agents
    ADD CONSTRAINT print_agents_pkey PRIMARY KEY (id);


--
-- Name: receta_cierres receta_cierres_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_cierres
    ADD CONSTRAINT receta_cierres_pkey PRIMARY KEY (id);


--
-- Name: receta_entregas receta_entregas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_entregas
    ADD CONSTRAINT receta_entregas_pkey PRIMARY KEY (id);


--
-- Name: receta_medicamento receta_medicamento_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_medicamento
    ADD CONSTRAINT receta_medicamento_pkey PRIMARY KEY (id);


--
-- Name: receta_solicitudes receta_solicitudes_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_solicitudes
    ADD CONSTRAINT receta_solicitudes_pkey PRIMARY KEY (id);


--
-- Name: recetas recetas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recetas
    ADD CONSTRAINT recetas_pkey PRIMARY KEY (id);


--
-- Name: recurso_asignaciones recurso_asignaciones_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recurso_asignaciones
    ADD CONSTRAINT recurso_asignaciones_pkey PRIMARY KEY (id);


--
-- Name: revisiones_juridicas revisiones_juridicas_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.revisiones_juridicas
    ADD CONSTRAINT revisiones_juridicas_pkey PRIMARY KEY (id);


--
-- Name: agenda_asistentes salud_agenda_asistentes_tenant_id_asistente_id_medico_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_asistentes
    ADD CONSTRAINT salud_agenda_asistentes_tenant_id_asistente_id_medico_id_unique UNIQUE (tenant_id, asistente_id, medico_id);


--
-- Name: certificados_profesionales salud_certificados_profesionales_tenant_id_user_id_fingerprint_; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.certificados_profesionales
    ADD CONSTRAINT salud_certificados_profesionales_tenant_id_user_id_fingerprint_ UNIQUE (tenant_id, user_id, fingerprint);


--
-- Name: checador_dispositivos salud_checador_dispositivos_uuid_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_dispositivos
    ADD CONSTRAINT salud_checador_dispositivos_uuid_unique UNIQUE (uuid);


--
-- Name: checador_marcajes salud_checador_marcajes_operacion_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_marcajes
    ADD CONSTRAINT salud_checador_marcajes_operacion_unique UNIQUE (tenant_id, operacion_id);


--
-- Name: cie10_catalog salud_cie10_catalog_clave_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cie10_catalog
    ADD CONSTRAINT salud_cie10_catalog_clave_unique UNIQUE (clave);


--
-- Name: clinic_connections salud_clinic_connections_tenant_id_provider_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_connections
    ADD CONSTRAINT salud_clinic_connections_tenant_id_provider_unique UNIQUE (tenant_id, provider);


--
-- Name: clinic_messages salud_clinic_messages_tenant_id_deduplication_key_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_messages
    ADD CONSTRAINT salud_clinic_messages_tenant_id_deduplication_key_unique UNIQUE (tenant_id, deduplication_key);


--
-- Name: clinical_archives salud_clinical_archives_tenant_id_archive_id_part_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinical_archives
    ADD CONSTRAINT salud_clinical_archives_tenant_id_archive_id_part_unique UNIQUE (tenant_id, archive_id, part);


--
-- Name: comisiones_bancarias salud_comisiones_bancarias_tenant_id_metodo_plazo_meses_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.comisiones_bancarias
    ADD CONSTRAINT salud_comisiones_bancarias_tenant_id_metodo_plazo_meses_unique UNIQUE (tenant_id, metodo, plazo_meses);


--
-- Name: compras_ordenes salud_compras_ordenes_folio_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_ordenes
    ADD CONSTRAINT salud_compras_ordenes_folio_unique UNIQUE (folio);


--
-- Name: compras_usuario_almacenes salud_compras_usuario_almacenes_tenant_id_user_id_almacen_id_un; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_usuario_almacenes
    ADD CONSTRAINT salud_compras_usuario_almacenes_tenant_id_user_id_almacen_id_un UNIQUE (tenant_id, user_id, almacen_id);


--
-- Name: consultorios salud_consultorios_tenant_id_codigo_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultorios
    ADD CONSTRAINT salud_consultorios_tenant_id_codigo_unique UNIQUE (tenant_id, codigo);


--
-- Name: cotizaciones salud_cotizaciones_tenant_id_folio_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizaciones
    ADD CONSTRAINT salud_cotizaciones_tenant_id_folio_unique UNIQUE (tenant_id, folio);


--
-- Name: dgis_lotes_exportacion salud_dgis_lotes_exportacion_folio_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.dgis_lotes_exportacion
    ADD CONSTRAINT salud_dgis_lotes_exportacion_folio_unique UNIQUE (folio);


--
-- Name: documentos_intercambio salud_documentos_intercambio_tenant_id_paciente_id_document_has; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.documentos_intercambio
    ADD CONSTRAINT salud_documentos_intercambio_tenant_id_paciente_id_document_has UNIQUE (tenant_id, paciente_id, document_hash);


--
-- Name: ece_audit_logs salud_ece_audit_logs_event_uuid_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.ece_audit_logs
    ADD CONSTRAINT salud_ece_audit_logs_event_uuid_unique UNIQUE (event_uuid);


--
-- Name: edge_devices salud_edge_devices_tenant_id_fingerprint_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.edge_devices
    ADD CONSTRAINT salud_edge_devices_tenant_id_fingerprint_unique UNIQUE (tenant_id, fingerprint);


--
-- Name: farmacia_almacenes salud_farmacia_almacenes_tenant_id_codigo_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacenes
    ADD CONSTRAINT salud_farmacia_almacenes_tenant_id_codigo_unique UNIQUE (tenant_id, codigo);


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_movimiento_hash_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT salud_farmacia_movimientos_movimiento_hash_unique UNIQUE (movimiento_hash);


--
-- Name: farmacia_solicitud_partidas salud_farmacia_solicitud_partidas_solicitud_id_articulo_general; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitud_partidas
    ADD CONSTRAINT salud_farmacia_solicitud_partidas_solicitud_id_articulo_general UNIQUE (solicitud_id, articulo_general_id);


--
-- Name: farmacia_solicitud_partidas salud_farmacia_solicitud_partidas_solicitud_id_medicamento_id_u; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitud_partidas
    ADD CONSTRAINT salud_farmacia_solicitud_partidas_solicitud_id_medicamento_id_u UNIQUE (solicitud_id, medicamento_id);


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_tenant_id_folio_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_tenant_id_folio_unique UNIQUE (tenant_id, folio);


--
-- Name: lab_convenios salud_lab_convenios_tenant_id_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_convenios
    ADD CONSTRAINT salud_lab_convenios_tenant_id_id_unique UNIQUE (tenant_id, id);


--
-- Name: lab_estudios salud_lab_estudios_tenant_id_codigo_version_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_estudios
    ADD CONSTRAINT salud_lab_estudios_tenant_id_codigo_version_unique UNIQUE (tenant_id, codigo, version);


--
-- Name: lab_estudios salud_lab_estudios_tenant_id_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_estudios
    ADD CONSTRAINT salud_lab_estudios_tenant_id_id_unique UNIQUE (tenant_id, id);


--
-- Name: lab_muestras salud_lab_muestras_tenant_id_codigo_etiqueta_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT salud_lab_muestras_tenant_id_codigo_etiqueta_unique UNIQUE (tenant_id, codigo_etiqueta);


--
-- Name: lab_muestras salud_lab_muestras_tenant_id_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT salud_lab_muestras_tenant_id_id_unique UNIQUE (tenant_id, id);


--
-- Name: lab_orden_partidas salud_lab_orden_partidas_tenant_id_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_orden_partidas
    ADD CONSTRAINT salud_lab_orden_partidas_tenant_id_id_unique UNIQUE (tenant_id, id);


--
-- Name: lab_ordenes salud_lab_ordenes_tenant_id_folio_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT salud_lab_ordenes_tenant_id_folio_unique UNIQUE (tenant_id, folio);


--
-- Name: lab_ordenes salud_lab_ordenes_tenant_id_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT salud_lab_ordenes_tenant_id_id_unique UNIQUE (tenant_id, id);


--
-- Name: lab_proveedores salud_lab_proveedores_tenant_id_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_proveedores
    ADD CONSTRAINT salud_lab_proveedores_tenant_id_id_unique UNIQUE (tenant_id, id);


--
-- Name: lab_resultados salud_lab_resultados_tenant_id_partida_id_version_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_resultados
    ADD CONSTRAINT salud_lab_resultados_tenant_id_partida_id_version_unique UNIQUE (tenant_id, partida_id, version);


--
-- Name: message_consents salud_message_consents_tenant_id_paciente_id_category_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.message_consents
    ADD CONSTRAINT salud_message_consents_tenant_id_paciente_id_category_unique UNIQUE (tenant_id, paciente_id, category);


--
-- Name: paquetes salud_paquetes_tenant_id_clave_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquetes
    ADD CONSTRAINT salud_paquetes_tenant_id_clave_unique UNIQUE (tenant_id, clave);


--
-- Name: payment_orders salud_payment_orders_connection_id_payment_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.payment_orders
    ADD CONSTRAINT salud_payment_orders_connection_id_payment_id_unique UNIQUE (connection_id, payment_id);


--
-- Name: perfiles_profesionales salud_perfiles_profesionales_user_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_profesionales
    ADD CONSTRAINT salud_perfiles_profesionales_user_id_unique UNIQUE (user_id);


--
-- Name: pos_devoluciones salud_pos_devoluciones_tenant_id_folio_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devoluciones
    ADD CONSTRAINT salud_pos_devoluciones_tenant_id_folio_unique UNIQUE (tenant_id, folio);


--
-- Name: pos_ventas salud_pos_ventas_tenant_id_folio_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_tenant_id_folio_unique UNIQUE (tenant_id, folio);


--
-- Name: pos_ventas salud_pos_ventas_tenant_id_idempotency_key_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_tenant_id_idempotency_key_unique UNIQUE (tenant_id, idempotency_key);


--
-- Name: print_agents salud_print_agents_edge_device_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.print_agents
    ADD CONSTRAINT salud_print_agents_edge_device_id_unique UNIQUE (edge_device_id);


--
-- Name: receta_cierres salud_receta_cierres_tenant_id_operacion_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_cierres
    ADD CONSTRAINT salud_receta_cierres_tenant_id_operacion_id_unique UNIQUE (tenant_id, operacion_id);


--
-- Name: receta_cierres salud_receta_cierres_tenant_id_solicitud_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_cierres
    ADD CONSTRAINT salud_receta_cierres_tenant_id_solicitud_id_unique UNIQUE (tenant_id, solicitud_id);


--
-- Name: receta_entregas salud_receta_entregas_tenant_id_operacion_id_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_entregas
    ADD CONSTRAINT salud_receta_entregas_tenant_id_operacion_id_unique UNIQUE (tenant_id, operacion_id);


--
-- Name: receta_solicitudes salud_receta_solicitudes_tenant_id_folio_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_solicitudes
    ADD CONSTRAINT salud_receta_solicitudes_tenant_id_folio_unique UNIQUE (tenant_id, folio);


--
-- Name: receta_solicitudes salud_receta_solicitudes_tenant_id_nota_id_nota_version_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_solicitudes
    ADD CONSTRAINT salud_receta_solicitudes_tenant_id_nota_id_nota_version_unique UNIQUE (tenant_id, nota_id, nota_version);


--
-- Name: sellos_tiempo_clinicos salud_sellos_tiempo_clinicos_tenant_id_firma_id_response_hash_u; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.sellos_tiempo_clinicos
    ADD CONSTRAINT salud_sellos_tiempo_clinicos_tenant_id_firma_id_response_hash_u UNIQUE (tenant_id, firma_id, response_hash);


--
-- Name: servicios salud_servicios_tenant_id_clave_unique; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicios
    ADD CONSTRAINT salud_servicios_tenant_id_clave_unique UNIQUE (tenant_id, clave);


--
-- Name: sellos_tiempo_clinicos sellos_tiempo_clinicos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.sellos_tiempo_clinicos
    ADD CONSTRAINT sellos_tiempo_clinicos_pkey PRIMARY KEY (id);


--
-- Name: servicio_insumos servicio_insumos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_insumos
    ADD CONSTRAINT servicio_insumos_pkey PRIMARY KEY (id);


--
-- Name: servicio_precios servicio_precios_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_precios
    ADD CONSTRAINT servicio_precios_pkey PRIMARY KEY (id);


--
-- Name: servicio_tipos servicio_tipos_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_tipos
    ADD CONSTRAINT servicio_tipos_pkey PRIMARY KEY (id);


--
-- Name: servicios servicios_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicios
    ADD CONSTRAINT servicios_pkey PRIMARY KEY (id);


--
-- Name: signos_vitales signos_vitales_pkey; Type: CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.signos_vitales
    ADD CONSTRAINT signos_vitales_pkey PRIMARY KEY (id);


--
-- Name: access_exceptions access_exceptions_pkey; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.access_exceptions
    ADD CONSTRAINT access_exceptions_pkey PRIMARY KEY (id);


--
-- Name: break_glass_accesses break_glass_accesses_pkey; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.break_glass_accesses
    ADD CONSTRAINT break_glass_accesses_pkey PRIMARY KEY (id);


--
-- Name: data_access_log data_access_log_pkey; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_access_log
    ADD CONSTRAINT data_access_log_pkey PRIMARY KEY (id);


--
-- Name: data_exports data_exports_pkey; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_exports
    ADD CONSTRAINT data_exports_pkey PRIMARY KEY (id);


--
-- Name: query_policies query_policies_pkey; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.query_policies
    ADD CONSTRAINT query_policies_pkey PRIMARY KEY (id);


--
-- Name: registered_devices registered_devices_pkey; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.registered_devices
    ADD CONSTRAINT registered_devices_pkey PRIMARY KEY (id);


--
-- Name: data_exports security_data_exports_folio_unique; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_exports
    ADD CONSTRAINT security_data_exports_folio_unique UNIQUE (folio);


--
-- Name: data_exports security_data_exports_token_descarga_unique; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_exports
    ADD CONSTRAINT security_data_exports_token_descarga_unique UNIQUE (token_descarga);


--
-- Name: registered_devices security_registered_devices_tenant_id_device_uuid_unique; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.registered_devices
    ADD CONSTRAINT security_registered_devices_tenant_id_device_uuid_unique UNIQUE (tenant_id, device_uuid);


--
-- Name: tenant_access_policies security_tenant_access_policies_tenant_id_unique; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.tenant_access_policies
    ADD CONSTRAINT security_tenant_access_policies_tenant_id_unique UNIQUE (tenant_id);


--
-- Name: tenant_access_policies tenant_access_policies_pkey; Type: CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.tenant_access_policies
    ADD CONSTRAINT tenant_access_policies_pkey PRIMARY KEY (id);


--
-- Name: catalogos_codigos_postales_codigo_postal_index; Type: INDEX; Schema: catalogos; Owner: -
--

CREATE INDEX catalogos_codigos_postales_codigo_postal_index ON catalogos.codigos_postales USING btree (codigo_postal);


--
-- Name: catalogos_codigos_postales_cvegeo_municipio_index; Type: INDEX; Schema: catalogos; Owner: -
--

CREATE INDEX catalogos_codigos_postales_cvegeo_municipio_index ON catalogos.codigos_postales USING btree (cvegeo_municipio);


--
-- Name: catalogos_dgis_catalogos_generales_tipo_index; Type: INDEX; Schema: catalogos; Owner: -
--

CREATE INDEX catalogos_dgis_catalogos_generales_tipo_index ON catalogos.dgis_catalogos_generales USING btree (tipo);


--
-- Name: catalogos_establecimientos_clues_entidad_clave_index; Type: INDEX; Schema: catalogos; Owner: -
--

CREATE INDEX catalogos_establecimientos_clues_entidad_clave_index ON catalogos.establecimientos_clues USING btree (entidad_clave);


--
-- Name: catalogos_establecimientos_clues_nombre_unidad_index; Type: INDEX; Schema: catalogos; Owner: -
--

CREATE INDEX catalogos_establecimientos_clues_nombre_unidad_index ON catalogos.establecimientos_clues USING btree (nombre_unidad);


--
-- Name: catalogos_localidades_entidad_clave_municipio_clave_index; Type: INDEX; Schema: catalogos; Owner: -
--

CREATE INDEX catalogos_localidades_entidad_clave_municipio_clave_index ON catalogos.localidades USING btree (entidad_clave, municipio_clave);


--
-- Name: catalogos_municipios_entidad_clave_index; Type: INDEX; Schema: catalogos; Owner: -
--

CREATE INDEX catalogos_municipios_entidad_clave_index ON catalogos.municipios USING btree (entidad_clave);


--
-- Name: catalogos_municipios_entidad_clave_municipio_clave_index; Type: INDEX; Schema: catalogos; Owner: -
--

CREATE INDEX catalogos_municipios_entidad_clave_municipio_clave_index ON catalogos.municipios USING btree (entidad_clave, municipio_clave);


--
-- Name: almacen_general_existencias_unica; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX almacen_general_existencias_unica ON public.almacen_general_existencias USING btree (tenant_id, almacen_id, articulo_id, COALESCE(lote, ''::character varying));


--
-- Name: cuenta_movimientos_tenant_cuenta_rubro_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX cuenta_movimientos_tenant_cuenta_rubro_idx ON public.cuenta_movimientos USING btree (tenant_id, cuenta_id, rubro);


--
-- Name: facturacion_comprobantes_tenant_id_status_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX facturacion_comprobantes_tenant_id_status_index ON public.facturacion_comprobantes USING btree (tenant_id, status);


--
-- Name: facturacion_comprobantes_tenant_id_uuid_sat_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX facturacion_comprobantes_tenant_id_uuid_sat_index ON public.facturacion_comprobantes USING btree (tenant_id, uuid_sat);


--
-- Name: facturacion_csd_tenant_activo_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX facturacion_csd_tenant_activo_idx ON public.facturacion_csd USING btree (tenant_id, activo);


--
-- Name: facturacion_csd_tenant_rfc_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX facturacion_csd_tenant_rfc_idx ON public.facturacion_csd USING btree (tenant_id, rfc);


--
-- Name: jobs_queue_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX jobs_queue_index ON public.jobs USING btree (queue);


--
-- Name: model_has_permissions_model_id_model_type_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX model_has_permissions_model_id_model_type_index ON public.model_has_permissions USING btree (model_id, model_type);


--
-- Name: model_has_permissions_team_foreign_key_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX model_has_permissions_team_foreign_key_index ON public.model_has_permissions USING btree (team_id);


--
-- Name: model_has_permissions_team_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX model_has_permissions_team_idx ON public.model_has_permissions USING btree (team_id);


--
-- Name: model_has_permissions_team_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX model_has_permissions_team_unique ON public.model_has_permissions USING btree (team_id, permission_id, model_id, model_type) NULLS NOT DISTINCT;


--
-- Name: model_has_roles_model_id_model_type_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX model_has_roles_model_id_model_type_index ON public.model_has_roles USING btree (model_id, model_type);


--
-- Name: model_has_roles_team_foreign_key_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX model_has_roles_team_foreign_key_index ON public.model_has_roles USING btree (team_id);


--
-- Name: model_has_roles_team_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX model_has_roles_team_idx ON public.model_has_roles USING btree (team_id);


--
-- Name: model_has_roles_team_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX model_has_roles_team_unique ON public.model_has_roles USING btree (team_id, role_id, model_id, model_type) NULLS NOT DISTINCT;


--
-- Name: personal_access_tokens_expires_at_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX personal_access_tokens_expires_at_index ON public.personal_access_tokens USING btree (expires_at);


--
-- Name: personal_access_tokens_tokenable_type_tokenable_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX personal_access_tokens_tokenable_type_tokenable_id_index ON public.personal_access_tokens USING btree (tokenable_type, tokenable_id);


--
-- Name: platform_backups_status_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX platform_backups_status_index ON public.platform_backups USING btree (status);


--
-- Name: public_almacen_categorias_clave_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_almacen_categorias_clave_index ON public.almacen_categorias USING btree (clave);


--
-- Name: public_almacen_categorias_tenant_id_activo_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_almacen_categorias_tenant_id_activo_index ON public.almacen_categorias USING btree (tenant_id, activo);


--
-- Name: public_almacen_general_existencias_tenant_id_almacen_id_articul; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_almacen_general_existencias_tenant_id_almacen_id_articul ON public.almacen_general_existencias USING btree (tenant_id, almacen_id, articulo_id);


--
-- Name: public_almacen_general_movimientos_tenant_id_articulo_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_almacen_general_movimientos_tenant_id_articulo_id_index ON public.almacen_general_movimientos USING btree (tenant_id, articulo_id);


--
-- Name: public_almacen_general_movimientos_tenant_id_tipo_ocurrido_en_i; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_almacen_general_movimientos_tenant_id_tipo_ocurrido_en_i ON public.almacen_general_movimientos USING btree (tenant_id, tipo, ocurrido_en);


--
-- Name: public_articulos_generales_tenant_id_codigo_barras_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_articulos_generales_tenant_id_codigo_barras_index ON public.articulos_generales USING btree (tenant_id, codigo_barras);


--
-- Name: public_catalogo_unidades_medida_clave_sat_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_catalogo_unidades_medida_clave_sat_index ON public.catalogo_unidades_medida USING btree (clave_sat);


--
-- Name: public_catalogo_unidades_medida_tenant_id_activo_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_catalogo_unidades_medida_tenant_id_activo_index ON public.catalogo_unidades_medida USING btree (tenant_id, activo);


--
-- Name: public_cuentas_paciente_tenant_id_paciente_id_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_cuentas_paciente_tenant_id_paciente_id_estado_index ON public.cuentas_paciente USING btree (tenant_id, paciente_id, estado);


--
-- Name: public_diagnostico_ordenes_tenant_id_paciente_id_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_diagnostico_ordenes_tenant_id_paciente_id_estado_index ON public.diagnostico_ordenes USING btree (tenant_id, paciente_id, estado);


--
-- Name: public_gobierno_acciones_correctivas_tenant_id_registro_id_esta; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_gobierno_acciones_correctivas_tenant_id_registro_id_esta ON public.gobierno_acciones_correctivas USING btree (tenant_id, registro_id, estado);


--
-- Name: public_gobierno_registros_tenant_id_tipo_estado_vence_en_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_gobierno_registros_tenant_id_tipo_estado_vence_en_index ON public.gobierno_registros USING btree (tenant_id, tipo, estado, vence_en);


--
-- Name: public_hospital_admisiones_tenant_id_paciente_id_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_hospital_admisiones_tenant_id_paciente_id_estado_index ON public.hospital_admisiones USING btree (tenant_id, paciente_id, estado);


--
-- Name: public_integracion_eventos_tenant_id_estandar_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_integracion_eventos_tenant_id_estandar_estado_index ON public.integracion_eventos USING btree (tenant_id, estandar, estado);


--
-- Name: public_nomina_corridas_tenant_id_periodo_id_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_nomina_corridas_tenant_id_periodo_id_estado_index ON public.nomina_corridas USING btree (tenant_id, periodo_id, estado);


--
-- Name: public_nomina_periodos_tenant_id_estado_inicio_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_nomina_periodos_tenant_id_estado_inicio_index ON public.nomina_periodos USING btree (tenant_id, estado, inicio);


--
-- Name: public_notifications_notifiable_type_notifiable_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_notifications_notifiable_type_notifiable_id_index ON public.notifications USING btree (notifiable_type, notifiable_id);


--
-- Name: public_permisos_temporales_tenant_id_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_permisos_temporales_tenant_id_user_id_index ON public.permisos_temporales USING btree (tenant_id, user_id);


--
-- Name: public_permisos_temporales_vence_en_revocado_en_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_permisos_temporales_vence_en_revocado_en_index ON public.permisos_temporales USING btree (vence_en, revocado_en);


--
-- Name: public_quirofano_casos_tenant_id_estado_programado_en_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_quirofano_casos_tenant_id_estado_programado_en_index ON public.quirofano_casos USING btree (tenant_id, estado, programado_en);


--
-- Name: public_rrhh_acciones_riesgo_tenant_id_riesgo_id_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_acciones_riesgo_tenant_id_riesgo_id_estado_index ON public.rrhh_acciones_riesgo USING btree (tenant_id, riesgo_id, estado);


--
-- Name: public_rrhh_asistencias_tenant_id_fecha_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_asistencias_tenant_id_fecha_estado_index ON public.rrhh_asistencias USING btree (tenant_id, fecha, estado);


--
-- Name: public_rrhh_contratos_tenant_id_empleado_id_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_contratos_tenant_id_empleado_id_estado_index ON public.rrhh_contratos USING btree (tenant_id, empleado_id, estado);


--
-- Name: public_rrhh_cuentas_bancarias_tenant_id_empleado_id_activa_inde; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_cuentas_bancarias_tenant_id_empleado_id_activa_inde ON public.rrhh_cuentas_bancarias USING btree (tenant_id, empleado_id, activa);


--
-- Name: public_rrhh_departamentos_tenant_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_departamentos_tenant_id_index ON public.rrhh_departamentos USING btree (tenant_id);


--
-- Name: public_rrhh_documentos_tenant_id_empleado_id_tipo_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_documentos_tenant_id_empleado_id_tipo_index ON public.rrhh_documentos USING btree (tenant_id, empleado_id, tipo);


--
-- Name: public_rrhh_empleados_tenant_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_empleados_tenant_id_index ON public.rrhh_empleados USING btree (tenant_id);


--
-- Name: public_rrhh_incapacidades_tenant_id_empleado_id_inicio_fin_inde; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_incapacidades_tenant_id_empleado_id_inicio_fin_inde ON public.rrhh_incapacidades USING btree (tenant_id, empleado_id, inicio, fin);


--
-- Name: public_rrhh_movimientos_laborales_tenant_id_empleado_id_ocurrid; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_movimientos_laborales_tenant_id_empleado_id_ocurrid ON public.rrhh_movimientos_laborales USING btree (tenant_id, empleado_id, ocurrido_en);


--
-- Name: public_rrhh_permisos_tenant_id_empleado_id_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_permisos_tenant_id_empleado_id_estado_index ON public.rrhh_permisos USING btree (tenant_id, empleado_id, estado);


--
-- Name: public_rrhh_puestos_tenant_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_puestos_tenant_id_index ON public.rrhh_puestos USING btree (tenant_id);


--
-- Name: public_rrhh_riesgos_trabajo_tenant_id_empleado_id_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_rrhh_riesgos_trabajo_tenant_id_empleado_id_estado_index ON public.rrhh_riesgos_trabajo USING btree (tenant_id, empleado_id, estado);


--
-- Name: public_sucursales_clues_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_sucursales_clues_index ON public.sucursales USING btree (clues);


--
-- Name: public_suscripciones_estado_fecha_fin_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_suscripciones_estado_fecha_fin_index ON public.suscripciones USING btree (estado, fecha_fin);


--
-- Name: public_urgencias_episodios_tenant_id_prioridad_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX public_urgencias_episodios_tenant_id_prioridad_estado_index ON public.urgencias_episodios USING btree (tenant_id, prioridad, estado);


--
-- Name: roles_team_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX roles_team_idx ON public.roles USING btree (team_id);


--
-- Name: roles_team_name_guard_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX roles_team_name_guard_unique ON public.roles USING btree (team_id, name, guard_name) NULLS NOT DISTINCT;


--
-- Name: security_audit_events_hash_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX security_audit_events_hash_index ON public.security_audit_events USING btree (hash);


--
-- Name: security_audit_events_request_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX security_audit_events_request_id_index ON public.security_audit_events USING btree (request_id);


--
-- Name: security_audit_events_tenant_id_event_created_at_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX security_audit_events_tenant_id_event_created_at_index ON public.security_audit_events USING btree (tenant_id, event, created_at);


--
-- Name: sessions_last_activity_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX sessions_last_activity_index ON public.sessions USING btree (last_activity);


--
-- Name: sessions_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX sessions_user_id_index ON public.sessions USING btree (user_id);


--
-- Name: suscripciones_tenant_vigente_uidx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX suscripciones_tenant_vigente_uidx ON public.suscripciones USING btree (tenant_id) WHERE ((estado)::text = ANY ((ARRAY['prueba'::character varying, 'activa'::character varying, 'en_gracia'::character varying, 'suspendida'::character varying])::text[]));


--
-- Name: tenants_deshabilitado_en_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tenants_deshabilitado_en_index ON public.tenants USING btree (deshabilitado_en);


--
-- Name: tenants_estado_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tenants_estado_index ON public.tenants USING btree (estado);


--
-- Name: tenants_fecha_limite_purga_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tenants_fecha_limite_purga_index ON public.tenants USING btree (fecha_limite_purga);


--
-- Name: tenants_hexafact_tenant_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tenants_hexafact_tenant_id_index ON public.tenants USING btree (hexafact_tenant_id);


--
-- Name: esp_guia_tenant_esp_activo_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX esp_guia_tenant_esp_activo_idx ON salud.especialidad_guia_dgis USING btree (tenant_id, especialidad_id, activo);


--
-- Name: especialidad_guia_dgis_global_uq; Type: INDEX; Schema: salud; Owner: -
--

CREATE UNIQUE INDEX especialidad_guia_dgis_global_uq ON salud.especialidad_guia_dgis USING btree (especialidad_id, guia_tipo) WHERE (tenant_id IS NULL);


--
-- Name: especialidad_guia_dgis_tenant_uq; Type: INDEX; Schema: salud; Owner: -
--

CREATE UNIQUE INDEX especialidad_guia_dgis_tenant_uq ON salud.especialidad_guia_dgis USING btree (tenant_id, especialidad_id, guia_tipo) WHERE (tenant_id IS NOT NULL);


--
-- Name: farmacia_almacenes_mostrador_por_sucursal; Type: INDEX; Schema: salud; Owner: -
--

CREATE UNIQUE INDEX farmacia_almacenes_mostrador_por_sucursal ON salud.farmacia_almacenes USING btree (tenant_id, sucursal_id) WHERE (((tipo)::text = 'mostrador'::text) AND activo);


--
-- Name: notas_receta_source; Type: INDEX; Schema: salud; Owner: -
--

CREATE UNIQUE INDEX notas_receta_source ON salud.notas_clinicas USING btree (tenant_id, id, version, firma_hash);


--
-- Name: pos_turnos_un_abierto_por_caja; Type: INDEX; Schema: salud; Owner: -
--

CREATE UNIQUE INDEX pos_turnos_un_abierto_por_caja ON salud.pos_turnos USING btree (tenant_id, sucursal_id, caja) WHERE ((estado)::text = 'abierto'::text);


--
-- Name: receta_solicitud_tenant_id; Type: INDEX; Schema: salud; Owner: -
--

CREATE UNIQUE INDEX receta_solicitud_tenant_id ON salud.receta_solicitudes USING btree (tenant_id, id);


--
-- Name: salud_agenda_asistentes_tenant_id_asistente_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_agenda_asistentes_tenant_id_asistente_id_activo_index ON salud.agenda_asistentes USING btree (tenant_id, asistente_id, activo);


--
-- Name: salud_agenda_citas_tenant_id_consultorio_id_inicia_en_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_agenda_citas_tenant_id_consultorio_id_inicia_en_index ON salud.agenda_citas USING btree (tenant_id, consultorio_id, inicia_en);


--
-- Name: salud_agenda_citas_tenant_id_paciente_id_inicia_en_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_agenda_citas_tenant_id_paciente_id_inicia_en_index ON salud.agenda_citas USING btree (tenant_id, paciente_id, inicia_en);


--
-- Name: salud_agenda_citas_tenant_id_profesional_id_inicia_en_estado_in; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_agenda_citas_tenant_id_profesional_id_inicia_en_estado_in ON salud.agenda_citas USING btree (tenant_id, profesional_id, inicia_en, estado);


--
-- Name: salud_agenda_disponibilidades_tenant_id_profesional_id_dia_sema; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_agenda_disponibilidades_tenant_id_profesional_id_dia_sema ON salud.agenda_disponibilidades USING btree (tenant_id, profesional_id, dia_semana);


--
-- Name: salud_autorizaciones_tenant_id_documento_tipo_documento_id_inde; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_autorizaciones_tenant_id_documento_tipo_documento_id_inde ON salud.autorizaciones USING btree (tenant_id, documento_tipo, documento_id);


--
-- Name: salud_autorizaciones_tenant_id_estado_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_autorizaciones_tenant_id_estado_index ON salud.autorizaciones USING btree (tenant_id, estado);


--
-- Name: salud_checador_correc_emp_fecha_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_checador_correc_emp_fecha_idx ON salud.checador_correcciones USING btree (tenant_id, empleado_id, fecha_jornada);


--
-- Name: salud_checador_correc_tenant_estado_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_checador_correc_tenant_estado_idx ON salud.checador_correcciones USING btree (tenant_id, estado);


--
-- Name: salud_checador_disp_tenant_activo_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_checador_disp_tenant_activo_idx ON salud.checador_dispositivos USING btree (tenant_id, activo);


--
-- Name: salud_checador_disp_tenant_tipo_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_checador_disp_tenant_tipo_idx ON salud.checador_dispositivos USING btree (tenant_id, tipo_dispositivo);


--
-- Name: salud_checador_he_emp_fecha_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_checador_he_emp_fecha_idx ON salud.checador_horas_extra USING btree (tenant_id, empleado_id, fecha);


--
-- Name: salud_checador_he_tenant_estado_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_checador_he_tenant_estado_idx ON salud.checador_horas_extra USING btree (tenant_id, estado);


--
-- Name: salud_checador_marcajes_emp_fecha_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_checador_marcajes_emp_fecha_idx ON salud.checador_marcajes USING btree (tenant_id, empleado_id, ocurrido_en);


--
-- Name: salud_checador_marcajes_tipo_fecha_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_checador_marcajes_tipo_fecha_idx ON salud.checador_marcajes USING btree (tenant_id, tipo_evento, ocurrido_en);


--
-- Name: salud_clinic_messages_tenant_id_state_due_at_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_clinic_messages_tenant_id_state_due_at_index ON salud.clinic_messages USING btree (tenant_id, state, due_at);


--
-- Name: salud_clinic_print_jobs_tenant_id_sucursal_id_state_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_clinic_print_jobs_tenant_id_sucursal_id_state_index ON salud.clinic_print_jobs USING btree (tenant_id, sucursal_id, state);


--
-- Name: salud_cobros_tenant_id_cobrado_en_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_cobros_tenant_id_cobrado_en_index ON salud.cobros USING btree (tenant_id, cobrado_en);


--
-- Name: salud_cobros_tenant_id_profesional_id_estado_cobrado_en_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_cobros_tenant_id_profesional_id_estado_cobrado_en_index ON salud.cobros USING btree (tenant_id, profesional_id, estado, cobrado_en);


--
-- Name: salud_compras_ordenes_tenant_id_almacen_id_estado_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_compras_ordenes_tenant_id_almacen_id_estado_index ON salud.compras_ordenes USING btree (tenant_id, almacen_id, estado);


--
-- Name: salud_compras_proveedores_tenant_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_compras_proveedores_tenant_id_activo_index ON salud.compras_proveedores USING btree (tenant_id, activo);


--
-- Name: salud_consentimientos_tenant_id_paciente_id_estado_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_consentimientos_tenant_id_paciente_id_estado_index ON salud.consentimientos USING btree (tenant_id, paciente_id, estado);


--
-- Name: salud_consultorios_tenant_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_consultorios_tenant_id_activo_index ON salud.consultorios USING btree (tenant_id, activo);


--
-- Name: salud_cotizaciones_tenant_id_paciente_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_cotizaciones_tenant_id_paciente_id_index ON salud.cotizaciones USING btree (tenant_id, paciente_id);


--
-- Name: salud_dgis_lotes_exportacion_tenant_id_guia_tipo_created_at_ind; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_dgis_lotes_exportacion_tenant_id_guia_tipo_created_at_ind ON salud.dgis_lotes_exportacion USING btree (tenant_id, guia_tipo, created_at);


--
-- Name: salud_ece_audit_logs_hash_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_ece_audit_logs_hash_index ON salud.ece_audit_logs USING btree (hash);


--
-- Name: salud_ece_audit_logs_request_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_ece_audit_logs_request_id_index ON salud.ece_audit_logs USING btree (request_id);


--
-- Name: salud_encuentros_clinicos_tenant_id_paciente_id_estado_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_encuentros_clinicos_tenant_id_paciente_id_estado_index ON salud.encuentros_clinicos USING btree (tenant_id, paciente_id, estado);


--
-- Name: salud_enmiendas_clinicas_tenant_id_nota_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_enmiendas_clinicas_tenant_id_nota_id_index ON salud.enmiendas_clinicas USING btree (tenant_id, nota_id);


--
-- Name: salud_espacio_tipos_clave_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_espacio_tipos_clave_index ON salud.espacio_tipos USING btree (clave);


--
-- Name: salud_espacio_tipos_tenant_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_espacio_tipos_tenant_id_activo_index ON salud.espacio_tipos USING btree (tenant_id, activo);


--
-- Name: salud_especialidades_medicas_clave_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_especialidades_medicas_clave_index ON salud.especialidades_medicas USING btree (clave);


--
-- Name: salud_especialidades_medicas_tenant_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_especialidades_medicas_tenant_id_activo_index ON salud.especialidades_medicas USING btree (tenant_id, activo);


--
-- Name: salud_evaluaciones_especializadas_tenant_id_guia_tipo_estado_in; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_evaluaciones_especializadas_tenant_id_guia_tipo_estado_in ON salud.evaluaciones_especializadas USING btree (tenant_id, guia_tipo, estado);


--
-- Name: salud_evaluaciones_especializadas_tenant_id_paciente_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_evaluaciones_especializadas_tenant_id_paciente_id_index ON salud.evaluaciones_especializadas USING btree (tenant_id, paciente_id);


--
-- Name: salud_farmacia_almacen_tipos_clave_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_almacen_tipos_clave_index ON salud.farmacia_almacen_tipos USING btree (clave);


--
-- Name: salud_farmacia_almacen_tipos_tenant_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_almacen_tipos_tenant_id_activo_index ON salud.farmacia_almacen_tipos USING btree (tenant_id, activo);


--
-- Name: salud_farmacia_almacenes_tenant_consultorio_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_almacenes_tenant_consultorio_idx ON salud.farmacia_almacenes USING btree (tenant_id, consultorio_id);


--
-- Name: salud_farmacia_almacenes_tenant_id_tipo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_almacenes_tenant_id_tipo_index ON salud.farmacia_almacenes USING btree (tenant_id, tipo);


--
-- Name: salud_farmacia_movimientos_tenant_id_medicamento_id_lote_id_ocu; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_movimientos_tenant_id_medicamento_id_lote_id_ocu ON salud.farmacia_movimientos USING btree (tenant_id, medicamento_id, lote_id, ocurrido_en);


--
-- Name: salud_farmacia_movimientos_tenant_id_tipo_ocurrido_en_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_movimientos_tenant_id_tipo_ocurrido_en_index ON salud.farmacia_movimientos USING btree (tenant_id, tipo, ocurrido_en);


--
-- Name: salud_farmacia_solicitud_partidas_tenant_id_medicamento_id_inde; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_solicitud_partidas_tenant_id_medicamento_id_inde ON salud.farmacia_solicitud_partidas USING btree (tenant_id, medicamento_id);


--
-- Name: salud_farmacia_solicitudes_canal_area_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_solicitudes_canal_area_idx ON salud.farmacia_solicitudes USING btree (tenant_id, canal, area_origen, estado);


--
-- Name: salud_farmacia_solicitudes_paciente_canal_idx; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_solicitudes_paciente_canal_idx ON salud.farmacia_solicitudes USING btree (tenant_id, paciente_id, canal);


--
-- Name: salud_farmacia_solicitudes_tenant_id_almacen_solicitante_id_est; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_solicitudes_tenant_id_almacen_solicitante_id_est ON salud.farmacia_solicitudes USING btree (tenant_id, almacen_solicitante_id, estado);


--
-- Name: salud_farmacia_solicitudes_tenant_id_almacen_surtidor_id_estado; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_solicitudes_tenant_id_almacen_surtidor_id_estado ON salud.farmacia_solicitudes USING btree (tenant_id, almacen_surtidor_id, estado);


--
-- Name: salud_farmacia_solicitudes_tenant_id_canal_solicitante_user_id_; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_solicitudes_tenant_id_canal_solicitante_user_id_ ON salud.farmacia_solicitudes USING btree (tenant_id, canal, solicitante_user_id);


--
-- Name: salud_farmacia_solicitudes_tenant_id_departamento_id_estado_ind; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_farmacia_solicitudes_tenant_id_departamento_id_estado_ind ON salud.farmacia_solicitudes USING btree (tenant_id, departamento_id, estado);


--
-- Name: salud_firmas_avanzadas_tenant_id_nota_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_firmas_avanzadas_tenant_id_nota_id_index ON salud.firmas_avanzadas USING btree (tenant_id, nota_id);


--
-- Name: salud_hospital_cuidados_tenant_id_admision_id_registrado_en_ind; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_hospital_cuidados_tenant_id_admision_id_registrado_en_ind ON salud.hospital_cuidados USING btree (tenant_id, admision_id, registrado_en);


--
-- Name: salud_hospital_cuidados_tenant_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_hospital_cuidados_tenant_id_index ON salud.hospital_cuidados USING btree (tenant_id);


--
-- Name: salud_interconsultas_tenant_id_especialista_id_estado_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_interconsultas_tenant_id_especialista_id_estado_index ON salud.interconsultas USING btree (tenant_id, especialista_id, estado);


--
-- Name: salud_interconsultas_tenant_id_paciente_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_interconsultas_tenant_id_paciente_id_index ON salud.interconsultas USING btree (tenant_id, paciente_id);


--
-- Name: salud_lab_convenios_tenant_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lab_convenios_tenant_id_index ON salud.lab_convenios USING btree (tenant_id);


--
-- Name: salud_lab_estudios_tenant_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lab_estudios_tenant_id_index ON salud.lab_estudios USING btree (tenant_id);


--
-- Name: salud_lab_muestras_tenant_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lab_muestras_tenant_id_index ON salud.lab_muestras USING btree (tenant_id);


--
-- Name: salud_lab_orden_partidas_tenant_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lab_orden_partidas_tenant_id_index ON salud.lab_orden_partidas USING btree (tenant_id);


--
-- Name: salud_lab_ordenes_tenant_id_estado_solicitada_en_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lab_ordenes_tenant_id_estado_solicitada_en_index ON salud.lab_ordenes USING btree (tenant_id, estado, solicitada_en);


--
-- Name: salud_lab_ordenes_tenant_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lab_ordenes_tenant_id_index ON salud.lab_ordenes USING btree (tenant_id);


--
-- Name: salud_lab_proveedores_tenant_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lab_proveedores_tenant_id_index ON salud.lab_proveedores USING btree (tenant_id);


--
-- Name: salud_lab_resultados_tenant_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lab_resultados_tenant_id_index ON salud.lab_resultados USING btree (tenant_id);


--
-- Name: salud_liquidaciones_honorarios_tenant_id_profesional_id_periodo; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_liquidaciones_honorarios_tenant_id_profesional_id_periodo ON salud.liquidaciones_honorarios USING btree (tenant_id, profesional_id, periodo_inicio);


--
-- Name: salud_lotes_medicamentos_tenant_id_medicamento_id_fecha_caducid; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_lotes_medicamentos_tenant_id_medicamento_id_fecha_caducid ON salud.lotes_medicamentos USING btree (tenant_id, medicamento_id, fecha_caducidad);


--
-- Name: salud_medicamento_categorias_clave_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_medicamento_categorias_clave_index ON salud.medicamento_categorias USING btree (clave);


--
-- Name: salud_medicamento_categorias_tenant_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_medicamento_categorias_tenant_id_activo_index ON salud.medicamento_categorias USING btree (tenant_id, activo);


--
-- Name: salud_medicamentos_tenant_id_codigo_barras_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_medicamentos_tenant_id_codigo_barras_index ON salud.medicamentos USING btree (tenant_id, codigo_barras);


--
-- Name: salud_medicamentos_tenant_id_stock_minimo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_medicamentos_tenant_id_stock_minimo_index ON salud.medicamentos USING btree (tenant_id, stock_minimo);


--
-- Name: salud_medicamentos_tenant_id_uso_venta_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_medicamentos_tenant_id_uso_venta_activo_index ON salud.medicamentos USING btree (tenant_id, uso_venta, activo);


--
-- Name: salud_message_consents_tenant_id_phone_hash_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_message_consents_tenant_id_phone_hash_index ON salud.message_consents USING btree (tenant_id, phone_hash);


--
-- Name: salud_notas_clinicas_tenant_id_paciente_id_estado_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_notas_clinicas_tenant_id_paciente_id_estado_index ON salud.notas_clinicas USING btree (tenant_id, paciente_id, estado);


--
-- Name: salud_perfil_documento_tipos_clave_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_perfil_documento_tipos_clave_index ON salud.perfil_documento_tipos USING btree (clave);


--
-- Name: salud_perfil_documento_tipos_tenant_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_perfil_documento_tipos_tenant_id_activo_index ON salud.perfil_documento_tipos USING btree (tenant_id, activo);


--
-- Name: salud_perfil_documentos_tenant_id_perfil_profesional_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_perfil_documentos_tenant_id_perfil_profesional_id_index ON salud.perfil_documentos USING btree (tenant_id, perfil_profesional_id);


--
-- Name: salud_perfil_documentos_tenant_id_user_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_perfil_documentos_tenant_id_user_id_index ON salud.perfil_documentos USING btree (tenant_id, user_id);


--
-- Name: salud_perfiles_profesionales_tenant_id_tipo_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_perfiles_profesionales_tenant_id_tipo_activo_index ON salud.perfiles_profesionales USING btree (tenant_id, tipo, activo);


--
-- Name: salud_perfiles_solicitud_tenant_id_departamento_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_perfiles_solicitud_tenant_id_departamento_id_index ON salud.perfiles_solicitud USING btree (tenant_id, departamento_id);


--
-- Name: salud_perfiles_solicitud_tenant_id_perfil_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_perfiles_solicitud_tenant_id_perfil_index ON salud.perfiles_solicitud USING btree (tenant_id, perfil);


--
-- Name: salud_pos_venta_partidas_tenant_id_venta_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_pos_venta_partidas_tenant_id_venta_id_index ON salud.pos_venta_partidas USING btree (tenant_id, venta_id);


--
-- Name: salud_pos_ventas_tenant_id_turno_id_estado_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_pos_ventas_tenant_id_turno_id_estado_index ON salud.pos_ventas USING btree (tenant_id, turno_id, estado);


--
-- Name: salud_receta_entregas_tenant_id_solicitud_id_partida_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_receta_entregas_tenant_id_solicitud_id_partida_index ON salud.receta_entregas USING btree (tenant_id, solicitud_id, partida);


--
-- Name: salud_recurso_asignaciones_tenant_id_consultorio_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_recurso_asignaciones_tenant_id_consultorio_id_index ON salud.recurso_asignaciones USING btree (tenant_id, consultorio_id);


--
-- Name: salud_recurso_asignaciones_tenant_id_user_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_recurso_asignaciones_tenant_id_user_id_index ON salud.recurso_asignaciones USING btree (tenant_id, user_id);


--
-- Name: salud_servicio_insumos_tenant_id_servicio_id_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_servicio_insumos_tenant_id_servicio_id_index ON salud.servicio_insumos USING btree (tenant_id, servicio_id);


--
-- Name: salud_servicio_tipos_clave_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_servicio_tipos_clave_index ON salud.servicio_tipos USING btree (clave);


--
-- Name: salud_servicio_tipos_tenant_id_activo_index; Type: INDEX; Schema: salud; Owner: -
--

CREATE INDEX salud_servicio_tipos_tenant_id_activo_index ON salud.servicio_tipos USING btree (tenant_id, activo);


--
-- Name: security_access_exceptions_tenant_id_user_id_status_valido_desd; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_access_exceptions_tenant_id_user_id_status_valido_desd ON security.access_exceptions USING btree (tenant_id, user_id, status, valido_desde, valido_hasta);


--
-- Name: security_break_glass_accesses_tenant_id_user_id_paciente_id_exp; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_break_glass_accesses_tenant_id_user_id_paciente_id_exp ON security.break_glass_accesses USING btree (tenant_id, user_id, paciente_id, expires_at);


--
-- Name: security_data_access_log_tenant_id_accion_created_at_index; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_data_access_log_tenant_id_accion_created_at_index ON security.data_access_log USING btree (tenant_id, accion, created_at);


--
-- Name: security_data_access_log_tenant_id_paciente_id_created_at_index; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_data_access_log_tenant_id_paciente_id_created_at_index ON security.data_access_log USING btree (tenant_id, paciente_id, created_at);


--
-- Name: security_data_access_log_tenant_id_user_id_created_at_index; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_data_access_log_tenant_id_user_id_created_at_index ON security.data_access_log USING btree (tenant_id, user_id, created_at);


--
-- Name: security_data_exports_tenant_id_estado_index; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_data_exports_tenant_id_estado_index ON security.data_exports USING btree (tenant_id, estado);


--
-- Name: security_data_exports_tenant_id_tipo_index; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_data_exports_tenant_id_tipo_index ON security.data_exports USING btree (tenant_id, tipo);


--
-- Name: security_query_policies_tenant_id_role_index; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_query_policies_tenant_id_role_index ON security.query_policies USING btree (tenant_id, role);


--
-- Name: security_query_policies_tenant_id_user_id_index; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_query_policies_tenant_id_user_id_index ON security.query_policies USING btree (tenant_id, user_id);


--
-- Name: security_registered_devices_tenant_id_user_id_status_index; Type: INDEX; Schema: security; Owner: -
--

CREATE INDEX security_registered_devices_tenant_id_user_id_status_index ON security.registered_devices USING btree (tenant_id, user_id, status);


--
-- Name: almacen_general_movimientos almacen_general_movimientos_immutable; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER almacen_general_movimientos_immutable BEFORE DELETE OR UPDATE ON public.almacen_general_movimientos FOR EACH ROW EXECUTE FUNCTION public.prevent_general_movement_mutation();


--
-- Name: almacen_general_movimientos almacen_general_movimientos_no_truncate; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER almacen_general_movimientos_no_truncate BEFORE TRUNCATE ON public.almacen_general_movimientos FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: rrhh_movimientos_laborales public_rrhh_movimientos_laborales_no_truncate; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER public_rrhh_movimientos_laborales_no_truncate BEFORE TRUNCATE ON public.rrhh_movimientos_laborales FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: security_audit_events public_security_audit_events_no_truncate; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER public_security_audit_events_no_truncate BEFORE TRUNCATE ON public.security_audit_events FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: rrhh_movimientos_laborales rrhh_movimientos_laborales_immutable; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER rrhh_movimientos_laborales_immutable BEFORE DELETE OR UPDATE ON public.rrhh_movimientos_laborales FOR EACH ROW EXECUTE FUNCTION public.prevent_hr_history_mutation();


--
-- Name: security_audit_events security_audit_append_only; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER security_audit_append_only BEFORE DELETE OR UPDATE ON public.security_audit_events FOR EACH ROW EXECUTE FUNCTION public.prevent_security_audit_mutation();


--
-- Name: cobros cobros_inmutables; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER cobros_inmutables BEFORE DELETE OR UPDATE ON salud.cobros FOR EACH ROW EXECUTE FUNCTION salud.cobros_inmutables();


--
-- Name: cobros cobros_iva_inmutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER cobros_iva_inmutable BEFORE UPDATE ON salud.cobros FOR EACH ROW EXECUTE FUNCTION salud.cobros_iva_inmutable();


--
-- Name: consentimientos consentimientos_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER consentimientos_immutable BEFORE DELETE OR UPDATE ON salud.consentimientos FOR EACH ROW EXECUTE FUNCTION salud.prevent_signed_clinical_record_mutation();


--
-- Name: ece_audit_logs ece_audit_ledger_append_only; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER ece_audit_ledger_append_only BEFORE DELETE OR UPDATE ON salud.ece_audit_logs FOR EACH ROW EXECUTE FUNCTION salud.prevent_ece_audit_ledger_mutation();


--
-- Name: encuentros_clinicos encuentros_clinicos_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER encuentros_clinicos_immutable BEFORE DELETE OR UPDATE ON salud.encuentros_clinicos FOR EACH ROW EXECUTE FUNCTION salud.prevent_signed_clinical_record_mutation();


--
-- Name: enmiendas_clinicas enmiendas_clinicas_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER enmiendas_clinicas_immutable BEFORE DELETE OR UPDATE ON salud.enmiendas_clinicas FOR EACH ROW EXECUTE FUNCTION salud.prevent_signed_clinical_record_mutation();


--
-- Name: clinical_archives evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.clinical_archives FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: documentos_intercambio evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.documentos_intercambio FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: edge_documents evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.edge_documents FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: firmas_avanzadas evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.firmas_avanzadas FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: lab_resultados evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.lab_resultados FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: receta_cierres evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.receta_cierres FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: receta_entregas evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.receta_entregas FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: receta_solicitudes evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.receta_solicitudes FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: revisiones_juridicas evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.revisiones_juridicas FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: sellos_tiempo_clinicos evidence_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER evidence_immutable BEFORE DELETE OR UPDATE OR TRUNCATE ON salud.sellos_tiempo_clinicos FOR EACH STATEMENT EXECUTE FUNCTION salud.clinical_evidence_immutable();


--
-- Name: farmacia_movimientos farmacia_movimientos_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER farmacia_movimientos_immutable BEFORE DELETE OR UPDATE ON salud.farmacia_movimientos FOR EACH ROW EXECUTE FUNCTION salud.prevent_pharmacy_movement_mutation();


--
-- Name: notas_clinicas notas_clinicas_immutable; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER notas_clinicas_immutable BEFORE DELETE OR UPDATE ON salud.notas_clinicas FOR EACH ROW EXECUTE FUNCTION salud.prevent_signed_clinical_record_mutation();


--
-- Name: cobros salud_cobros_no_truncate; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER salud_cobros_no_truncate BEFORE TRUNCATE ON salud.cobros FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: consentimientos salud_consentimientos_no_truncate; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER salud_consentimientos_no_truncate BEFORE TRUNCATE ON salud.consentimientos FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: ece_audit_logs salud_ece_audit_logs_no_truncate; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER salud_ece_audit_logs_no_truncate BEFORE TRUNCATE ON salud.ece_audit_logs FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: encuentros_clinicos salud_encuentros_clinicos_no_truncate; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER salud_encuentros_clinicos_no_truncate BEFORE TRUNCATE ON salud.encuentros_clinicos FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: enmiendas_clinicas salud_enmiendas_clinicas_no_truncate; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER salud_enmiendas_clinicas_no_truncate BEFORE TRUNCATE ON salud.enmiendas_clinicas FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_no_truncate; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER salud_farmacia_movimientos_no_truncate BEFORE TRUNCATE ON salud.farmacia_movimientos FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: notas_clinicas salud_notas_clinicas_no_truncate; Type: TRIGGER; Schema: salud; Owner: -
--

CREATE TRIGGER salud_notas_clinicas_no_truncate BEFORE TRUNCATE ON salud.notas_clinicas FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_ledger_truncate();


--
-- Name: cliente_documentos cliente_documentos_cliente_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cliente_documentos
    ADD CONSTRAINT cliente_documentos_cliente_id_foreign FOREIGN KEY (cliente_id) REFERENCES public.clientes(id) ON DELETE CASCADE;


--
-- Name: cliente_documentos cliente_documentos_modulo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cliente_documentos
    ADD CONSTRAINT cliente_documentos_modulo_id_foreign FOREIGN KEY (modulo_id) REFERENCES public.modulos(id) ON DELETE CASCADE;


--
-- Name: cliente_documentos cliente_documentos_subido_por_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cliente_documentos
    ADD CONSTRAINT cliente_documentos_subido_por_user_id_foreign FOREIGN KEY (subido_por_user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: cliente_documentos cliente_documentos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cliente_documentos
    ADD CONSTRAINT cliente_documentos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: clientes clientes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clientes
    ADD CONSTRAINT clientes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: facturacion_comprobantes facturacion_comprobantes_created_by_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_comprobantes
    ADD CONSTRAINT facturacion_comprobantes_created_by_foreign FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: facturacion_comprobantes facturacion_comprobantes_paciente_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_comprobantes
    ADD CONSTRAINT facturacion_comprobantes_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id);


--
-- Name: facturacion_comprobantes facturacion_comprobantes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_comprobantes
    ADD CONSTRAINT facturacion_comprobantes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id);


--
-- Name: licencia_historial licencia_historial_licencia_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencia_historial
    ADD CONSTRAINT licencia_historial_licencia_id_foreign FOREIGN KEY (licencia_id) REFERENCES public.licencias(id) ON DELETE CASCADE;


--
-- Name: licencia_historial licencia_historial_realizado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencia_historial
    ADD CONSTRAINT licencia_historial_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id);


--
-- Name: licencias licencias_modulo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencias
    ADD CONSTRAINT licencias_modulo_id_foreign FOREIGN KEY (modulo_id) REFERENCES public.modulos(id) ON DELETE CASCADE;


--
-- Name: licencias licencias_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licencias
    ADD CONSTRAINT licencias_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: model_has_permissions model_has_permissions_permission_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.model_has_permissions
    ADD CONSTRAINT model_has_permissions_permission_id_foreign FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE CASCADE;


--
-- Name: model_has_roles model_has_roles_role_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.model_has_roles
    ADD CONSTRAINT model_has_roles_role_id_foreign FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE CASCADE;


--
-- Name: modulo_tenant modulo_tenant_modulo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulo_tenant
    ADD CONSTRAINT modulo_tenant_modulo_id_foreign FOREIGN KEY (modulo_id) REFERENCES public.modulos(id) ON DELETE CASCADE;


--
-- Name: modulo_tenant modulo_tenant_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulo_tenant
    ADD CONSTRAINT modulo_tenant_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: platform_backups platform_backups_triggered_by_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_backups
    ADD CONSTRAINT platform_backups_triggered_by_foreign FOREIGN KEY (triggered_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: platform_mail_settings platform_mail_settings_updated_by_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_mail_settings
    ADD CONSTRAINT platform_mail_settings_updated_by_foreign FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: almacen_categorias public_almacen_categorias_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_categorias
    ADD CONSTRAINT public_almacen_categorias_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: almacen_general_existencias public_almacen_general_existencias_almacen_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_existencias
    ADD CONSTRAINT public_almacen_general_existencias_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: almacen_general_existencias public_almacen_general_existencias_articulo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_existencias
    ADD CONSTRAINT public_almacen_general_existencias_articulo_id_foreign FOREIGN KEY (articulo_id) REFERENCES public.articulos_generales(id) ON DELETE RESTRICT;


--
-- Name: almacen_general_existencias public_almacen_general_existencias_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_existencias
    ADD CONSTRAINT public_almacen_general_existencias_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: almacen_general_movimientos public_almacen_general_movimientos_almacen_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_movimientos
    ADD CONSTRAINT public_almacen_general_movimientos_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: almacen_general_movimientos public_almacen_general_movimientos_articulo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_movimientos
    ADD CONSTRAINT public_almacen_general_movimientos_articulo_id_foreign FOREIGN KEY (articulo_id) REFERENCES public.articulos_generales(id) ON DELETE RESTRICT;


--
-- Name: almacen_general_movimientos public_almacen_general_movimientos_existencia_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_movimientos
    ADD CONSTRAINT public_almacen_general_movimientos_existencia_id_foreign FOREIGN KEY (existencia_id) REFERENCES public.almacen_general_existencias(id) ON DELETE RESTRICT;


--
-- Name: almacen_general_movimientos public_almacen_general_movimientos_realizado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_movimientos
    ADD CONSTRAINT public_almacen_general_movimientos_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: almacen_general_movimientos public_almacen_general_movimientos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.almacen_general_movimientos
    ADD CONSTRAINT public_almacen_general_movimientos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: articulos_generales public_articulos_generales_iva_validado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.articulos_generales
    ADD CONSTRAINT public_articulos_generales_iva_validado_por_foreign FOREIGN KEY (iva_validado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: articulos_generales public_articulos_generales_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.articulos_generales
    ADD CONSTRAINT public_articulos_generales_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: catalogo_unidades_medida public_catalogo_unidades_medida_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.catalogo_unidades_medida
    ADD CONSTRAINT public_catalogo_unidades_medida_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: cuenta_movimientos public_cuenta_movimientos_cuenta_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_movimientos
    ADD CONSTRAINT public_cuenta_movimientos_cuenta_id_foreign FOREIGN KEY (cuenta_id) REFERENCES public.cuentas_paciente(id) ON DELETE CASCADE;


--
-- Name: cuenta_movimientos public_cuenta_movimientos_realizado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_movimientos
    ADD CONSTRAINT public_cuenta_movimientos_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: cuenta_movimientos public_cuenta_movimientos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_movimientos
    ADD CONSTRAINT public_cuenta_movimientos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: cuenta_pagos public_cuenta_pagos_cuenta_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_pagos
    ADD CONSTRAINT public_cuenta_pagos_cuenta_id_foreign FOREIGN KEY (cuenta_id) REFERENCES public.cuentas_paciente(id) ON DELETE CASCADE;


--
-- Name: cuenta_pagos public_cuenta_pagos_recibido_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_pagos
    ADD CONSTRAINT public_cuenta_pagos_recibido_por_foreign FOREIGN KEY (recibido_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: cuenta_pagos public_cuenta_pagos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta_pagos
    ADD CONSTRAINT public_cuenta_pagos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: cuentas_paciente public_cuentas_paciente_admision_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuentas_paciente
    ADD CONSTRAINT public_cuentas_paciente_admision_id_foreign FOREIGN KEY (admision_id) REFERENCES public.hospital_admisiones(id) ON DELETE SET NULL;


--
-- Name: cuentas_paciente public_cuentas_paciente_paciente_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuentas_paciente
    ADD CONSTRAINT public_cuentas_paciente_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: cuentas_paciente public_cuentas_paciente_quirofano_caso_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuentas_paciente
    ADD CONSTRAINT public_cuentas_paciente_quirofano_caso_id_foreign FOREIGN KEY (quirofano_caso_id) REFERENCES public.quirofano_casos(id) ON DELETE SET NULL;


--
-- Name: cuentas_paciente public_cuentas_paciente_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuentas_paciente
    ADD CONSTRAINT public_cuentas_paciente_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: cuentas_paciente public_cuentas_paciente_urgencias_episodio_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuentas_paciente
    ADD CONSTRAINT public_cuentas_paciente_urgencias_episodio_id_foreign FOREIGN KEY (urgencias_episodio_id) REFERENCES public.urgencias_episodios(id) ON DELETE SET NULL;


--
-- Name: diagnostico_ordenes public_diagnostico_ordenes_paciente_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_ordenes
    ADD CONSTRAINT public_diagnostico_ordenes_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: diagnostico_ordenes public_diagnostico_ordenes_solicitada_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_ordenes
    ADD CONSTRAINT public_diagnostico_ordenes_solicitada_por_foreign FOREIGN KEY (solicitada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: diagnostico_ordenes public_diagnostico_ordenes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_ordenes
    ADD CONSTRAINT public_diagnostico_ordenes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: diagnostico_resultados public_diagnostico_resultados_orden_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_resultados
    ADD CONSTRAINT public_diagnostico_resultados_orden_id_foreign FOREIGN KEY (orden_id) REFERENCES public.diagnostico_ordenes(id) ON DELETE CASCADE;


--
-- Name: diagnostico_resultados public_diagnostico_resultados_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_resultados
    ADD CONSTRAINT public_diagnostico_resultados_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: diagnostico_resultados public_diagnostico_resultados_validado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.diagnostico_resultados
    ADD CONSTRAINT public_diagnostico_resultados_validado_por_foreign FOREIGN KEY (validado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: facturacion_comprobantes public_facturacion_comprobantes_cuenta_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_comprobantes
    ADD CONSTRAINT public_facturacion_comprobantes_cuenta_id_foreign FOREIGN KEY (cuenta_id) REFERENCES public.cuentas_paciente(id) ON DELETE SET NULL;


--
-- Name: facturacion_comprobantes public_facturacion_comprobantes_nomina_corrida_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_comprobantes
    ADD CONSTRAINT public_facturacion_comprobantes_nomina_corrida_id_foreign FOREIGN KEY (nomina_corrida_id) REFERENCES public.nomina_corridas(id) ON DELETE SET NULL;


--
-- Name: facturacion_csd public_facturacion_csd_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.facturacion_csd
    ADD CONSTRAINT public_facturacion_csd_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: gobierno_acciones_correctivas public_gobierno_acciones_correctivas_registro_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_acciones_correctivas
    ADD CONSTRAINT public_gobierno_acciones_correctivas_registro_id_foreign FOREIGN KEY (registro_id) REFERENCES public.gobierno_registros(id) ON DELETE CASCADE;


--
-- Name: gobierno_acciones_correctivas public_gobierno_acciones_correctivas_responsable_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_acciones_correctivas
    ADD CONSTRAINT public_gobierno_acciones_correctivas_responsable_id_foreign FOREIGN KEY (responsable_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: gobierno_acciones_correctivas public_gobierno_acciones_correctivas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_acciones_correctivas
    ADD CONSTRAINT public_gobierno_acciones_correctivas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: gobierno_evidencias public_gobierno_evidencias_cargada_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_evidencias
    ADD CONSTRAINT public_gobierno_evidencias_cargada_por_foreign FOREIGN KEY (cargada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: gobierno_evidencias public_gobierno_evidencias_registro_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_evidencias
    ADD CONSTRAINT public_gobierno_evidencias_registro_id_foreign FOREIGN KEY (registro_id) REFERENCES public.gobierno_registros(id) ON DELETE CASCADE;


--
-- Name: gobierno_evidencias public_gobierno_evidencias_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_evidencias
    ADD CONSTRAINT public_gobierno_evidencias_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: gobierno_registros public_gobierno_registros_responsable_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_registros
    ADD CONSTRAINT public_gobierno_registros_responsable_id_foreign FOREIGN KEY (responsable_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: gobierno_registros public_gobierno_registros_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gobierno_registros
    ADD CONSTRAINT public_gobierno_registros_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: hospital_admisiones public_hospital_admisiones_cama_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_admisiones
    ADD CONSTRAINT public_hospital_admisiones_cama_id_foreign FOREIGN KEY (cama_id) REFERENCES public.hospital_camas(id) ON DELETE RESTRICT;


--
-- Name: hospital_admisiones public_hospital_admisiones_paciente_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_admisiones
    ADD CONSTRAINT public_hospital_admisiones_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: hospital_admisiones public_hospital_admisiones_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_admisiones
    ADD CONSTRAINT public_hospital_admisiones_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: hospital_camas public_hospital_camas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_camas
    ADD CONSTRAINT public_hospital_camas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: hospital_traslados public_hospital_traslados_admision_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_traslados
    ADD CONSTRAINT public_hospital_traslados_admision_id_foreign FOREIGN KEY (admision_id) REFERENCES public.hospital_admisiones(id) ON DELETE CASCADE;


--
-- Name: hospital_traslados public_hospital_traslados_cama_destino_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_traslados
    ADD CONSTRAINT public_hospital_traslados_cama_destino_id_foreign FOREIGN KEY (cama_destino_id) REFERENCES public.hospital_camas(id) ON DELETE RESTRICT;


--
-- Name: hospital_traslados public_hospital_traslados_cama_origen_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_traslados
    ADD CONSTRAINT public_hospital_traslados_cama_origen_id_foreign FOREIGN KEY (cama_origen_id) REFERENCES public.hospital_camas(id) ON DELETE SET NULL;


--
-- Name: hospital_traslados public_hospital_traslados_realizado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_traslados
    ADD CONSTRAINT public_hospital_traslados_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: hospital_traslados public_hospital_traslados_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hospital_traslados
    ADD CONSTRAINT public_hospital_traslados_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: integracion_eventos public_integracion_eventos_creado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.integracion_eventos
    ADD CONSTRAINT public_integracion_eventos_creado_por_foreign FOREIGN KEY (creado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: integracion_eventos public_integracion_eventos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.integracion_eventos
    ADD CONSTRAINT public_integracion_eventos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: modulo_plan public_modulo_plan_modulo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulo_plan
    ADD CONSTRAINT public_modulo_plan_modulo_id_foreign FOREIGN KEY (modulo_id) REFERENCES public.modulos(id) ON DELETE CASCADE;


--
-- Name: modulo_plan public_modulo_plan_plan_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.modulo_plan
    ADD CONSTRAINT public_modulo_plan_plan_id_foreign FOREIGN KEY (plan_id) REFERENCES public.planes(id) ON DELETE CASCADE;


--
-- Name: nomina_conceptos public_nomina_conceptos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_conceptos
    ADD CONSTRAINT public_nomina_conceptos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: nomina_corridas public_nomina_corridas_aprobada_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_corridas
    ADD CONSTRAINT public_nomina_corridas_aprobada_por_foreign FOREIGN KEY (aprobada_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: nomina_corridas public_nomina_corridas_periodo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_corridas
    ADD CONSTRAINT public_nomina_corridas_periodo_id_foreign FOREIGN KEY (periodo_id) REFERENCES public.nomina_periodos(id) ON DELETE RESTRICT;


--
-- Name: nomina_corridas public_nomina_corridas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_corridas
    ADD CONSTRAINT public_nomina_corridas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: nomina_documentos public_nomina_documentos_corrida_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_documentos
    ADD CONSTRAINT public_nomina_documentos_corrida_id_foreign FOREIGN KEY (corrida_id) REFERENCES public.nomina_corridas(id) ON DELETE CASCADE;


--
-- Name: nomina_documentos public_nomina_documentos_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_documentos
    ADD CONSTRAINT public_nomina_documentos_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE RESTRICT;


--
-- Name: nomina_documentos public_nomina_documentos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_documentos
    ADD CONSTRAINT public_nomina_documentos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: nomina_partidas public_nomina_partidas_concepto_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_partidas
    ADD CONSTRAINT public_nomina_partidas_concepto_id_foreign FOREIGN KEY (concepto_id) REFERENCES public.nomina_conceptos(id) ON DELETE RESTRICT;


--
-- Name: nomina_partidas public_nomina_partidas_corrida_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_partidas
    ADD CONSTRAINT public_nomina_partidas_corrida_id_foreign FOREIGN KEY (corrida_id) REFERENCES public.nomina_corridas(id) ON DELETE CASCADE;


--
-- Name: nomina_partidas public_nomina_partidas_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_partidas
    ADD CONSTRAINT public_nomina_partidas_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE RESTRICT;


--
-- Name: nomina_partidas public_nomina_partidas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_partidas
    ADD CONSTRAINT public_nomina_partidas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: nomina_periodos public_nomina_periodos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.nomina_periodos
    ADD CONSTRAINT public_nomina_periodos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: notifications public_notifications_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT public_notifications_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: permisos_temporales public_permisos_temporales_otorgado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permisos_temporales
    ADD CONSTRAINT public_permisos_temporales_otorgado_por_foreign FOREIGN KEY (otorgado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: permisos_temporales public_permisos_temporales_permission_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permisos_temporales
    ADD CONSTRAINT public_permisos_temporales_permission_id_foreign FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE RESTRICT;


--
-- Name: permisos_temporales public_permisos_temporales_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permisos_temporales
    ADD CONSTRAINT public_permisos_temporales_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: permisos_temporales public_permisos_temporales_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permisos_temporales
    ADD CONSTRAINT public_permisos_temporales_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: quirofano_casos public_quirofano_casos_paciente_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.quirofano_casos
    ADD CONSTRAINT public_quirofano_casos_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: quirofano_casos public_quirofano_casos_solicitado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.quirofano_casos
    ADD CONSTRAINT public_quirofano_casos_solicitado_por_foreign FOREIGN KEY (solicitado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: quirofano_casos public_quirofano_casos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.quirofano_casos
    ADD CONSTRAINT public_quirofano_casos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_acciones_riesgo public_rrhh_acciones_riesgo_responsable_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_acciones_riesgo
    ADD CONSTRAINT public_rrhh_acciones_riesgo_responsable_id_foreign FOREIGN KEY (responsable_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: rrhh_acciones_riesgo public_rrhh_acciones_riesgo_riesgo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_acciones_riesgo
    ADD CONSTRAINT public_rrhh_acciones_riesgo_riesgo_id_foreign FOREIGN KEY (riesgo_id) REFERENCES public.rrhh_riesgos_trabajo(id) ON DELETE CASCADE;


--
-- Name: rrhh_acciones_riesgo public_rrhh_acciones_riesgo_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_acciones_riesgo
    ADD CONSTRAINT public_rrhh_acciones_riesgo_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_asistencias public_rrhh_asistencias_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_asistencias
    ADD CONSTRAINT public_rrhh_asistencias_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_asistencias public_rrhh_asistencias_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_asistencias
    ADD CONSTRAINT public_rrhh_asistencias_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_asistencias public_rrhh_asistencias_turno_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_asistencias
    ADD CONSTRAINT public_rrhh_asistencias_turno_id_foreign FOREIGN KEY (turno_id) REFERENCES public.rrhh_turnos(id) ON DELETE SET NULL;


--
-- Name: rrhh_contratos public_rrhh_contratos_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_contratos
    ADD CONSTRAINT public_rrhh_contratos_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_contratos public_rrhh_contratos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_contratos
    ADD CONSTRAINT public_rrhh_contratos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_cuentas_bancarias public_rrhh_cuentas_bancarias_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_cuentas_bancarias
    ADD CONSTRAINT public_rrhh_cuentas_bancarias_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_cuentas_bancarias public_rrhh_cuentas_bancarias_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_cuentas_bancarias
    ADD CONSTRAINT public_rrhh_cuentas_bancarias_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_departamentos public_rrhh_departamentos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_departamentos
    ADD CONSTRAINT public_rrhh_departamentos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_documentos public_rrhh_documentos_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_documentos
    ADD CONSTRAINT public_rrhh_documentos_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_documentos public_rrhh_documentos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_documentos
    ADD CONSTRAINT public_rrhh_documentos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_empleados public_rrhh_empleados_departamento_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados
    ADD CONSTRAINT public_rrhh_empleados_departamento_id_foreign FOREIGN KEY (departamento_id) REFERENCES public.rrhh_departamentos(id) ON DELETE RESTRICT;


--
-- Name: rrhh_empleados public_rrhh_empleados_puesto_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados
    ADD CONSTRAINT public_rrhh_empleados_puesto_id_foreign FOREIGN KEY (puesto_id) REFERENCES public.rrhh_puestos(id) ON DELETE RESTRICT;


--
-- Name: rrhh_empleados public_rrhh_empleados_reporta_a_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados
    ADD CONSTRAINT public_rrhh_empleados_reporta_a_id_foreign FOREIGN KEY (reporta_a_id) REFERENCES public.rrhh_empleados(id) ON DELETE SET NULL;


--
-- Name: rrhh_empleados public_rrhh_empleados_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados
    ADD CONSTRAINT public_rrhh_empleados_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_empleados public_rrhh_empleados_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_empleados
    ADD CONSTRAINT public_rrhh_empleados_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: rrhh_incapacidades public_rrhh_incapacidades_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_incapacidades
    ADD CONSTRAINT public_rrhh_incapacidades_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_incapacidades public_rrhh_incapacidades_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_incapacidades
    ADD CONSTRAINT public_rrhh_incapacidades_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_movimientos_laborales public_rrhh_movimientos_laborales_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_movimientos_laborales
    ADD CONSTRAINT public_rrhh_movimientos_laborales_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_movimientos_laborales public_rrhh_movimientos_laborales_realizado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_movimientos_laborales
    ADD CONSTRAINT public_rrhh_movimientos_laborales_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: rrhh_movimientos_laborales public_rrhh_movimientos_laborales_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_movimientos_laborales
    ADD CONSTRAINT public_rrhh_movimientos_laborales_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_permisos public_rrhh_permisos_aprobado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_permisos
    ADD CONSTRAINT public_rrhh_permisos_aprobado_por_foreign FOREIGN KEY (aprobado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: rrhh_permisos public_rrhh_permisos_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_permisos
    ADD CONSTRAINT public_rrhh_permisos_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_permisos public_rrhh_permisos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_permisos
    ADD CONSTRAINT public_rrhh_permisos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_puestos public_rrhh_puestos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_puestos
    ADD CONSTRAINT public_rrhh_puestos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_riesgos_trabajo public_rrhh_riesgos_trabajo_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_riesgos_trabajo
    ADD CONSTRAINT public_rrhh_riesgos_trabajo_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_riesgos_trabajo public_rrhh_riesgos_trabajo_reportado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_riesgos_trabajo
    ADD CONSTRAINT public_rrhh_riesgos_trabajo_reportado_por_foreign FOREIGN KEY (reportado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: rrhh_riesgos_trabajo public_rrhh_riesgos_trabajo_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_riesgos_trabajo
    ADD CONSTRAINT public_rrhh_riesgos_trabajo_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_saldos_vacaciones public_rrhh_saldos_vacaciones_empleado_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_saldos_vacaciones
    ADD CONSTRAINT public_rrhh_saldos_vacaciones_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: rrhh_saldos_vacaciones public_rrhh_saldos_vacaciones_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_saldos_vacaciones
    ADD CONSTRAINT public_rrhh_saldos_vacaciones_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: rrhh_turnos public_rrhh_turnos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.rrhh_turnos
    ADD CONSTRAINT public_rrhh_turnos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: suscripcion_adicionales public_suscripcion_adicionales_modulo_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripcion_adicionales
    ADD CONSTRAINT public_suscripcion_adicionales_modulo_id_foreign FOREIGN KEY (modulo_id) REFERENCES public.modulos(id) ON DELETE RESTRICT;


--
-- Name: suscripcion_adicionales public_suscripcion_adicionales_suscripcion_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripcion_adicionales
    ADD CONSTRAINT public_suscripcion_adicionales_suscripcion_id_foreign FOREIGN KEY (suscripcion_id) REFERENCES public.suscripciones(id) ON DELETE CASCADE;


--
-- Name: suscripcion_eventos public_suscripcion_eventos_realizado_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripcion_eventos
    ADD CONSTRAINT public_suscripcion_eventos_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: suscripcion_eventos public_suscripcion_eventos_suscripcion_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripcion_eventos
    ADD CONSTRAINT public_suscripcion_eventos_suscripcion_id_foreign FOREIGN KEY (suscripcion_id) REFERENCES public.suscripciones(id) ON DELETE CASCADE;


--
-- Name: suscripciones public_suscripciones_creada_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripciones
    ADD CONSTRAINT public_suscripciones_creada_por_foreign FOREIGN KEY (creada_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: suscripciones public_suscripciones_plan_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripciones
    ADD CONSTRAINT public_suscripciones_plan_id_foreign FOREIGN KEY (plan_id) REFERENCES public.planes(id) ON DELETE RESTRICT;


--
-- Name: suscripciones public_suscripciones_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.suscripciones
    ADD CONSTRAINT public_suscripciones_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: tenants public_tenants_plan_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenants
    ADD CONSTRAINT public_tenants_plan_id_foreign FOREIGN KEY (plan_id) REFERENCES public.planes(id) ON DELETE SET NULL;


--
-- Name: urgencias_episodios public_urgencias_episodios_atendido_por_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.urgencias_episodios
    ADD CONSTRAINT public_urgencias_episodios_atendido_por_foreign FOREIGN KEY (atendido_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: urgencias_episodios public_urgencias_episodios_paciente_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.urgencias_episodios
    ADD CONSTRAINT public_urgencias_episodios_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: urgencias_episodios public_urgencias_episodios_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.urgencias_episodios
    ADD CONSTRAINT public_urgencias_episodios_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: role_has_permissions role_has_permissions_permission_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_has_permissions
    ADD CONSTRAINT role_has_permissions_permission_id_foreign FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE CASCADE;


--
-- Name: role_has_permissions role_has_permissions_role_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_has_permissions
    ADD CONSTRAINT role_has_permissions_role_id_foreign FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE CASCADE;


--
-- Name: security_audit_events security_audit_events_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.security_audit_events
    ADD CONSTRAINT security_audit_events_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE SET NULL;


--
-- Name: security_audit_events security_audit_events_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.security_audit_events
    ADD CONSTRAINT security_audit_events_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sucursales sucursales_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sucursales
    ADD CONSTRAINT sucursales_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: tenant_settings tenant_settings_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenant_settings
    ADD CONSTRAINT tenant_settings_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE CASCADE;


--
-- Name: tenant_settings tenant_settings_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenant_settings
    ADD CONSTRAINT tenant_settings_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: users users_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE SET NULL;


--
-- Name: users users_tenant_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: receta_solicitudes receta_solicitud_source; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_solicitudes
    ADD CONSTRAINT receta_solicitud_source FOREIGN KEY (tenant_id, nota_id, nota_version, nota_hash) REFERENCES salud.notas_clinicas(tenant_id, id, version, firma_hash) ON DELETE RESTRICT;


--
-- Name: agenda_asistentes salud_agenda_asistentes_asistente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_asistentes
    ADD CONSTRAINT salud_agenda_asistentes_asistente_id_foreign FOREIGN KEY (asistente_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: agenda_asistentes salud_agenda_asistentes_medico_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_asistentes
    ADD CONSTRAINT salud_agenda_asistentes_medico_id_foreign FOREIGN KEY (medico_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: agenda_asistentes salud_agenda_asistentes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_asistentes
    ADD CONSTRAINT salud_agenda_asistentes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: agenda_citas salud_agenda_citas_consultorio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_citas
    ADD CONSTRAINT salud_agenda_citas_consultorio_id_foreign FOREIGN KEY (consultorio_id) REFERENCES salud.consultorios(id) ON DELETE SET NULL;


--
-- Name: agenda_citas salud_agenda_citas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_citas
    ADD CONSTRAINT salud_agenda_citas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: agenda_citas salud_agenda_citas_profesional_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_citas
    ADD CONSTRAINT salud_agenda_citas_profesional_id_foreign FOREIGN KEY (profesional_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: agenda_citas salud_agenda_citas_solicitada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_citas
    ADD CONSTRAINT salud_agenda_citas_solicitada_por_foreign FOREIGN KEY (solicitada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: agenda_citas salud_agenda_citas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_citas
    ADD CONSTRAINT salud_agenda_citas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: agenda_disponibilidades salud_agenda_disponibilidades_consultorio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_disponibilidades
    ADD CONSTRAINT salud_agenda_disponibilidades_consultorio_id_foreign FOREIGN KEY (consultorio_id) REFERENCES salud.consultorios(id) ON DELETE SET NULL;


--
-- Name: agenda_disponibilidades salud_agenda_disponibilidades_profesional_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_disponibilidades
    ADD CONSTRAINT salud_agenda_disponibilidades_profesional_id_foreign FOREIGN KEY (profesional_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: agenda_disponibilidades salud_agenda_disponibilidades_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.agenda_disponibilidades
    ADD CONSTRAINT salud_agenda_disponibilidades_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: antecedentes salud_antecedentes_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.antecedentes
    ADD CONSTRAINT salud_antecedentes_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE CASCADE;


--
-- Name: autorizaciones salud_autorizaciones_resuelta_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.autorizaciones
    ADD CONSTRAINT salud_autorizaciones_resuelta_por_foreign FOREIGN KEY (resuelta_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: autorizaciones salud_autorizaciones_solicitada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.autorizaciones
    ADD CONSTRAINT salud_autorizaciones_solicitada_por_foreign FOREIGN KEY (solicitada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: autorizaciones salud_autorizaciones_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.autorizaciones
    ADD CONSTRAINT salud_autorizaciones_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: certificados_profesionales salud_certificados_profesionales_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.certificados_profesionales
    ADD CONSTRAINT salud_certificados_profesionales_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: certificados_profesionales salud_certificados_profesionales_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.certificados_profesionales
    ADD CONSTRAINT salud_certificados_profesionales_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: checador_correcciones salud_checador_correcciones_aprobado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_correcciones
    ADD CONSTRAINT salud_checador_correcciones_aprobado_por_foreign FOREIGN KEY (aprobado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: checador_correcciones salud_checador_correcciones_empleado_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_correcciones
    ADD CONSTRAINT salud_checador_correcciones_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: checador_correcciones salud_checador_correcciones_marcaje_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_correcciones
    ADD CONSTRAINT salud_checador_correcciones_marcaje_id_foreign FOREIGN KEY (marcaje_id) REFERENCES salud.checador_marcajes(id) ON DELETE SET NULL;


--
-- Name: checador_correcciones salud_checador_correcciones_solicitado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_correcciones
    ADD CONSTRAINT salud_checador_correcciones_solicitado_por_foreign FOREIGN KEY (solicitado_por) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: checador_correcciones salud_checador_correcciones_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_correcciones
    ADD CONSTRAINT salud_checador_correcciones_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: checador_dispositivos salud_checador_dispositivos_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_dispositivos
    ADD CONSTRAINT salud_checador_dispositivos_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE SET NULL;


--
-- Name: checador_dispositivos salud_checador_dispositivos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_dispositivos
    ADD CONSTRAINT salud_checador_dispositivos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: checador_horas_extra salud_checador_horas_extra_autorizado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_horas_extra
    ADD CONSTRAINT salud_checador_horas_extra_autorizado_por_foreign FOREIGN KEY (autorizado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: checador_horas_extra salud_checador_horas_extra_corrida_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_horas_extra
    ADD CONSTRAINT salud_checador_horas_extra_corrida_id_foreign FOREIGN KEY (corrida_id) REFERENCES public.nomina_corridas(id) ON DELETE SET NULL;


--
-- Name: checador_horas_extra salud_checador_horas_extra_empleado_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_horas_extra
    ADD CONSTRAINT salud_checador_horas_extra_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: checador_horas_extra salud_checador_horas_extra_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_horas_extra
    ADD CONSTRAINT salud_checador_horas_extra_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: checador_marcajes salud_checador_marcajes_dispositivo_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_marcajes
    ADD CONSTRAINT salud_checador_marcajes_dispositivo_id_foreign FOREIGN KEY (dispositivo_id) REFERENCES salud.checador_dispositivos(id) ON DELETE SET NULL;


--
-- Name: checador_marcajes salud_checador_marcajes_empleado_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_marcajes
    ADD CONSTRAINT salud_checador_marcajes_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE CASCADE;


--
-- Name: checador_marcajes salud_checador_marcajes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.checador_marcajes
    ADD CONSTRAINT salud_checador_marcajes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: citas salud_citas_medico_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.citas
    ADD CONSTRAINT salud_citas_medico_id_foreign FOREIGN KEY (medico_id) REFERENCES salud.medicos(id);


--
-- Name: citas salud_citas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.citas
    ADD CONSTRAINT salud_citas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id);


--
-- Name: citas salud_citas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.citas
    ADD CONSTRAINT salud_citas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: clinic_connections salud_clinic_connections_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_connections
    ADD CONSTRAINT salud_clinic_connections_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: clinic_messages salud_clinic_messages_appointment_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_messages
    ADD CONSTRAINT salud_clinic_messages_appointment_id_foreign FOREIGN KEY (appointment_id) REFERENCES salud.agenda_citas(id) ON DELETE RESTRICT;


--
-- Name: clinic_messages salud_clinic_messages_connection_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_messages
    ADD CONSTRAINT salud_clinic_messages_connection_id_foreign FOREIGN KEY (connection_id) REFERENCES salud.clinic_connections(id) ON DELETE RESTRICT;


--
-- Name: clinic_messages salud_clinic_messages_consent_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_messages
    ADD CONSTRAINT salud_clinic_messages_consent_id_foreign FOREIGN KEY (consent_id) REFERENCES salud.message_consents(id) ON DELETE RESTRICT;


--
-- Name: clinic_messages salud_clinic_messages_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_messages
    ADD CONSTRAINT salud_clinic_messages_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: clinic_messages salud_clinic_messages_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_messages
    ADD CONSTRAINT salud_clinic_messages_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: clinic_print_jobs salud_clinic_print_jobs_agent_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_print_jobs
    ADD CONSTRAINT salud_clinic_print_jobs_agent_id_foreign FOREIGN KEY (agent_id) REFERENCES salud.print_agents(id) ON DELETE RESTRICT;


--
-- Name: clinic_print_jobs salud_clinic_print_jobs_document_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_print_jobs
    ADD CONSTRAINT salud_clinic_print_jobs_document_id_foreign FOREIGN KEY (document_id) REFERENCES salud.edge_documents(id) ON DELETE RESTRICT;


--
-- Name: clinic_print_jobs salud_clinic_print_jobs_printer_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_print_jobs
    ADD CONSTRAINT salud_clinic_print_jobs_printer_id_foreign FOREIGN KEY (printer_id) REFERENCES salud.clinic_printers(id) ON DELETE RESTRICT;


--
-- Name: clinic_print_jobs salud_clinic_print_jobs_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_print_jobs
    ADD CONSTRAINT salud_clinic_print_jobs_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE RESTRICT;


--
-- Name: clinic_print_jobs salud_clinic_print_jobs_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_print_jobs
    ADD CONSTRAINT salud_clinic_print_jobs_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: clinic_print_jobs salud_clinic_print_jobs_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_print_jobs
    ADD CONSTRAINT salud_clinic_print_jobs_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: clinic_printers salud_clinic_printers_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_printers
    ADD CONSTRAINT salud_clinic_printers_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE RESTRICT;


--
-- Name: clinic_printers salud_clinic_printers_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinic_printers
    ADD CONSTRAINT salud_clinic_printers_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: clinical_archives salud_clinical_archives_author_device_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinical_archives
    ADD CONSTRAINT salud_clinical_archives_author_device_id_foreign FOREIGN KEY (author_device_id) REFERENCES salud.edge_devices(id) ON DELETE RESTRICT;


--
-- Name: clinical_archives salud_clinical_archives_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.clinical_archives
    ADD CONSTRAINT salud_clinical_archives_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: cobros salud_cobros_agenda_cita_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros
    ADD CONSTRAINT salud_cobros_agenda_cita_id_foreign FOREIGN KEY (agenda_cita_id) REFERENCES salud.agenda_citas(id) ON DELETE SET NULL;


--
-- Name: cobros salud_cobros_cancelado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros
    ADD CONSTRAINT salud_cobros_cancelado_por_foreign FOREIGN KEY (cancelado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: cobros salud_cobros_cobrado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros
    ADD CONSTRAINT salud_cobros_cobrado_por_foreign FOREIGN KEY (cobrado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: cobros salud_cobros_liquidacion_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros
    ADD CONSTRAINT salud_cobros_liquidacion_id_foreign FOREIGN KEY (liquidacion_id) REFERENCES salud.liquidaciones_honorarios(id) ON DELETE RESTRICT;


--
-- Name: cobros salud_cobros_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros
    ADD CONSTRAINT salud_cobros_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: cobros salud_cobros_profesional_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros
    ADD CONSTRAINT salud_cobros_profesional_id_foreign FOREIGN KEY (profesional_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: cobros salud_cobros_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cobros
    ADD CONSTRAINT salud_cobros_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: comisiones_bancarias salud_comisiones_bancarias_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.comisiones_bancarias
    ADD CONSTRAINT salud_comisiones_bancarias_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: compras_orden_items salud_compras_orden_items_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_orden_items
    ADD CONSTRAINT salud_compras_orden_items_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id) ON DELETE SET NULL;


--
-- Name: compras_orden_items salud_compras_orden_items_orden_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_orden_items
    ADD CONSTRAINT salud_compras_orden_items_orden_id_foreign FOREIGN KEY (orden_id) REFERENCES salud.compras_ordenes(id) ON DELETE CASCADE;


--
-- Name: compras_orden_items salud_compras_orden_items_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_orden_items
    ADD CONSTRAINT salud_compras_orden_items_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: compras_ordenes salud_compras_ordenes_almacen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_ordenes
    ADD CONSTRAINT salud_compras_ordenes_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: compras_ordenes salud_compras_ordenes_autorizado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_ordenes
    ADD CONSTRAINT salud_compras_ordenes_autorizado_por_foreign FOREIGN KEY (autorizado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: compras_ordenes salud_compras_ordenes_creado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_ordenes
    ADD CONSTRAINT salud_compras_ordenes_creado_por_foreign FOREIGN KEY (creado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: compras_ordenes salud_compras_ordenes_proveedor_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_ordenes
    ADD CONSTRAINT salud_compras_ordenes_proveedor_id_foreign FOREIGN KEY (proveedor_id) REFERENCES salud.compras_proveedores(id) ON DELETE RESTRICT;


--
-- Name: compras_ordenes salud_compras_ordenes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_ordenes
    ADD CONSTRAINT salud_compras_ordenes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: compras_proveedores salud_compras_proveedores_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_proveedores
    ADD CONSTRAINT salud_compras_proveedores_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: compras_usuario_almacenes salud_compras_usuario_almacenes_almacen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_usuario_almacenes
    ADD CONSTRAINT salud_compras_usuario_almacenes_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE CASCADE;


--
-- Name: compras_usuario_almacenes salud_compras_usuario_almacenes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_usuario_almacenes
    ADD CONSTRAINT salud_compras_usuario_almacenes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: compras_usuario_almacenes salud_compras_usuario_almacenes_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.compras_usuario_almacenes
    ADD CONSTRAINT salud_compras_usuario_almacenes_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: consentimientos salud_consentimientos_encuentro_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consentimientos
    ADD CONSTRAINT salud_consentimientos_encuentro_id_foreign FOREIGN KEY (encuentro_id) REFERENCES salud.encuentros_clinicos(id) ON DELETE SET NULL;


--
-- Name: consentimientos salud_consentimientos_firmado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consentimientos
    ADD CONSTRAINT salud_consentimientos_firmado_por_foreign FOREIGN KEY (firmado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: consentimientos salud_consentimientos_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consentimientos
    ADD CONSTRAINT salud_consentimientos_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: consentimientos salud_consentimientos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consentimientos
    ADD CONSTRAINT salud_consentimientos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: consultas salud_consultas_cita_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultas
    ADD CONSTRAINT salud_consultas_cita_id_foreign FOREIGN KEY (cita_id) REFERENCES salud.citas(id) ON DELETE SET NULL;


--
-- Name: consultas salud_consultas_medico_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultas
    ADD CONSTRAINT salud_consultas_medico_id_foreign FOREIGN KEY (medico_id) REFERENCES salud.medicos(id);


--
-- Name: consultas salud_consultas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultas
    ADD CONSTRAINT salud_consultas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id);


--
-- Name: consultas salud_consultas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultas
    ADD CONSTRAINT salud_consultas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: consultorios salud_consultorios_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultorios
    ADD CONSTRAINT salud_consultorios_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE SET NULL;


--
-- Name: consultorios salud_consultorios_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.consultorios
    ADD CONSTRAINT salud_consultorios_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: cotizacion_pagos salud_cotizacion_pagos_cobro_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_pagos
    ADD CONSTRAINT salud_cotizacion_pagos_cobro_id_foreign FOREIGN KEY (cobro_id) REFERENCES salud.cobros(id) ON DELETE RESTRICT;


--
-- Name: cotizacion_pagos salud_cotizacion_pagos_cotizacion_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_pagos
    ADD CONSTRAINT salud_cotizacion_pagos_cotizacion_id_foreign FOREIGN KEY (cotizacion_id) REFERENCES salud.cotizaciones(id) ON DELETE RESTRICT;


--
-- Name: cotizacion_pagos salud_cotizacion_pagos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_pagos
    ADD CONSTRAINT salud_cotizacion_pagos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: cotizacion_partidas salud_cotizacion_partidas_articulo_general_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_partidas
    ADD CONSTRAINT salud_cotizacion_partidas_articulo_general_id_foreign FOREIGN KEY (articulo_general_id) REFERENCES public.articulos_generales(id) ON DELETE RESTRICT;


--
-- Name: cotizacion_partidas salud_cotizacion_partidas_cotizacion_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_partidas
    ADD CONSTRAINT salud_cotizacion_partidas_cotizacion_id_foreign FOREIGN KEY (cotizacion_id) REFERENCES salud.cotizaciones(id) ON DELETE RESTRICT;


--
-- Name: cotizacion_partidas salud_cotizacion_partidas_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_partidas
    ADD CONSTRAINT salud_cotizacion_partidas_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id) ON DELETE RESTRICT;


--
-- Name: cotizacion_partidas salud_cotizacion_partidas_paquete_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_partidas
    ADD CONSTRAINT salud_cotizacion_partidas_paquete_id_foreign FOREIGN KEY (paquete_id) REFERENCES salud.paquetes(id) ON DELETE RESTRICT;


--
-- Name: cotizacion_partidas salud_cotizacion_partidas_servicio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_partidas
    ADD CONSTRAINT salud_cotizacion_partidas_servicio_id_foreign FOREIGN KEY (servicio_id) REFERENCES salud.servicios(id) ON DELETE RESTRICT;


--
-- Name: cotizacion_partidas salud_cotizacion_partidas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizacion_partidas
    ADD CONSTRAINT salud_cotizacion_partidas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: cotizaciones salud_cotizaciones_elaborada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizaciones
    ADD CONSTRAINT salud_cotizaciones_elaborada_por_foreign FOREIGN KEY (elaborada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: cotizaciones salud_cotizaciones_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizaciones
    ADD CONSTRAINT salud_cotizaciones_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: cotizaciones salud_cotizaciones_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizaciones
    ADD CONSTRAINT salud_cotizaciones_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE RESTRICT;


--
-- Name: cotizaciones salud_cotizaciones_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.cotizaciones
    ADD CONSTRAINT salud_cotizaciones_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: dgis_lotes_exportacion salud_dgis_lotes_exportacion_generado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.dgis_lotes_exportacion
    ADD CONSTRAINT salud_dgis_lotes_exportacion_generado_por_foreign FOREIGN KEY (generado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: dgis_lotes_exportacion salud_dgis_lotes_exportacion_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.dgis_lotes_exportacion
    ADD CONSTRAINT salud_dgis_lotes_exportacion_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE SET NULL;


--
-- Name: dgis_lotes_exportacion salud_dgis_lotes_exportacion_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.dgis_lotes_exportacion
    ADD CONSTRAINT salud_dgis_lotes_exportacion_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: diagnosticos salud_diagnosticos_cie10_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.diagnosticos
    ADD CONSTRAINT salud_diagnosticos_cie10_id_foreign FOREIGN KEY (cie10_id) REFERENCES salud.cie10_catalog(id);


--
-- Name: diagnosticos salud_diagnosticos_consulta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.diagnosticos
    ADD CONSTRAINT salud_diagnosticos_consulta_id_foreign FOREIGN KEY (consulta_id) REFERENCES salud.consultas(id) ON DELETE CASCADE;


--
-- Name: documentos_intercambio salud_documentos_intercambio_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.documentos_intercambio
    ADD CONSTRAINT salud_documentos_intercambio_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: documentos_intercambio salud_documentos_intercambio_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.documentos_intercambio
    ADD CONSTRAINT salud_documentos_intercambio_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: documentos_intercambio salud_documentos_intercambio_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.documentos_intercambio
    ADD CONSTRAINT salud_documentos_intercambio_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: ece_audit_logs salud_ece_audit_logs_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.ece_audit_logs
    ADD CONSTRAINT salud_ece_audit_logs_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: ece_audit_logs salud_ece_audit_logs_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.ece_audit_logs
    ADD CONSTRAINT salud_ece_audit_logs_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: edge_devices salud_edge_devices_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.edge_devices
    ADD CONSTRAINT salud_edge_devices_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: edge_devices salud_edge_devices_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.edge_devices
    ADD CONSTRAINT salud_edge_devices_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: edge_documents salud_edge_documents_author_device_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.edge_documents
    ADD CONSTRAINT salud_edge_documents_author_device_id_foreign FOREIGN KEY (author_device_id) REFERENCES salud.edge_devices(id) ON DELETE RESTRICT;


--
-- Name: edge_documents salud_edge_documents_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.edge_documents
    ADD CONSTRAINT salud_edge_documents_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: edge_documents salud_edge_documents_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.edge_documents
    ADD CONSTRAINT salud_edge_documents_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: encuentros_clinicos salud_encuentros_clinicos_agenda_cita_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos
    ADD CONSTRAINT salud_encuentros_clinicos_agenda_cita_id_foreign FOREIGN KEY (agenda_cita_id) REFERENCES salud.agenda_citas(id) ON DELETE RESTRICT;


--
-- Name: encuentros_clinicos salud_encuentros_clinicos_cita_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos
    ADD CONSTRAINT salud_encuentros_clinicos_cita_id_foreign FOREIGN KEY (cita_id) REFERENCES salud.citas(id) ON DELETE SET NULL;


--
-- Name: encuentros_clinicos salud_encuentros_clinicos_firmado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos
    ADD CONSTRAINT salud_encuentros_clinicos_firmado_por_foreign FOREIGN KEY (firmado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: encuentros_clinicos salud_encuentros_clinicos_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos
    ADD CONSTRAINT salud_encuentros_clinicos_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: encuentros_clinicos salud_encuentros_clinicos_profesional_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos
    ADD CONSTRAINT salud_encuentros_clinicos_profesional_id_foreign FOREIGN KEY (profesional_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: encuentros_clinicos salud_encuentros_clinicos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.encuentros_clinicos
    ADD CONSTRAINT salud_encuentros_clinicos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: enfermeros salud_enfermeros_empleado_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enfermeros
    ADD CONSTRAINT salud_enfermeros_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE SET NULL;


--
-- Name: enfermeros salud_enfermeros_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enfermeros
    ADD CONSTRAINT salud_enfermeros_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: enmiendas_clinicas salud_enmiendas_clinicas_autor_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enmiendas_clinicas
    ADD CONSTRAINT salud_enmiendas_clinicas_autor_id_foreign FOREIGN KEY (autor_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: enmiendas_clinicas salud_enmiendas_clinicas_nota_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enmiendas_clinicas
    ADD CONSTRAINT salud_enmiendas_clinicas_nota_id_foreign FOREIGN KEY (nota_id) REFERENCES salud.notas_clinicas(id) ON DELETE RESTRICT;


--
-- Name: enmiendas_clinicas salud_enmiendas_clinicas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enmiendas_clinicas
    ADD CONSTRAINT salud_enmiendas_clinicas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: enmiendas_clinicas salud_enmiendas_clinicas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.enmiendas_clinicas
    ADD CONSTRAINT salud_enmiendas_clinicas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: espacio_tipos salud_espacio_tipos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.espacio_tipos
    ADD CONSTRAINT salud_espacio_tipos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: especialidad_guia_dgis salud_especialidad_guia_dgis_especialidad_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.especialidad_guia_dgis
    ADD CONSTRAINT salud_especialidad_guia_dgis_especialidad_id_foreign FOREIGN KEY (especialidad_id) REFERENCES salud.especialidades_medicas(id) ON DELETE CASCADE;


--
-- Name: especialidad_guia_dgis salud_especialidad_guia_dgis_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.especialidad_guia_dgis
    ADD CONSTRAINT salud_especialidad_guia_dgis_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: especialidades_medicas salud_especialidades_medicas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.especialidades_medicas
    ADD CONSTRAINT salud_especialidades_medicas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: evaluaciones_especializadas salud_evaluaciones_especializadas_encuentro_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.evaluaciones_especializadas
    ADD CONSTRAINT salud_evaluaciones_especializadas_encuentro_id_foreign FOREIGN KEY (encuentro_id) REFERENCES salud.encuentros_clinicos(id) ON DELETE SET NULL;


--
-- Name: evaluaciones_especializadas salud_evaluaciones_especializadas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.evaluaciones_especializadas
    ADD CONSTRAINT salud_evaluaciones_especializadas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: evaluaciones_especializadas salud_evaluaciones_especializadas_profesional_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.evaluaciones_especializadas
    ADD CONSTRAINT salud_evaluaciones_especializadas_profesional_id_foreign FOREIGN KEY (profesional_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: evaluaciones_especializadas salud_evaluaciones_especializadas_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.evaluaciones_especializadas
    ADD CONSTRAINT salud_evaluaciones_especializadas_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE SET NULL;


--
-- Name: evaluaciones_especializadas salud_evaluaciones_especializadas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.evaluaciones_especializadas
    ADD CONSTRAINT salud_evaluaciones_especializadas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: farmacia_almacen_tipos salud_farmacia_almacen_tipos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacen_tipos
    ADD CONSTRAINT salud_farmacia_almacen_tipos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: farmacia_almacenes salud_farmacia_almacenes_almacen_surtidor_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacenes
    ADD CONSTRAINT salud_farmacia_almacenes_almacen_surtidor_id_foreign FOREIGN KEY (almacen_surtidor_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE SET NULL;


--
-- Name: farmacia_almacenes salud_farmacia_almacenes_consultorio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacenes
    ADD CONSTRAINT salud_farmacia_almacenes_consultorio_id_foreign FOREIGN KEY (consultorio_id) REFERENCES salud.consultorios(id) ON DELETE SET NULL;


--
-- Name: farmacia_almacenes salud_farmacia_almacenes_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacenes
    ADD CONSTRAINT salud_farmacia_almacenes_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE SET NULL;


--
-- Name: farmacia_almacenes salud_farmacia_almacenes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_almacenes
    ADD CONSTRAINT salud_farmacia_almacenes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_almacen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT salud_farmacia_movimientos_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_lote_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT salud_farmacia_movimientos_lote_id_foreign FOREIGN KEY (lote_id) REFERENCES salud.lotes_medicamentos(id) ON DELETE RESTRICT;


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT salud_farmacia_movimientos_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id) ON DELETE RESTRICT;


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT salud_farmacia_movimientos_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE SET NULL;


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_realizado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT salud_farmacia_movimientos_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_receta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT salud_farmacia_movimientos_receta_id_foreign FOREIGN KEY (receta_id) REFERENCES salud.recetas(id) ON DELETE SET NULL;


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_movimientos
    ADD CONSTRAINT salud_farmacia_movimientos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: farmacia_solicitud_partidas salud_farmacia_solicitud_partidas_articulo_general_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitud_partidas
    ADD CONSTRAINT salud_farmacia_solicitud_partidas_articulo_general_id_foreign FOREIGN KEY (articulo_general_id) REFERENCES public.articulos_generales(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitud_partidas salud_farmacia_solicitud_partidas_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitud_partidas
    ADD CONSTRAINT salud_farmacia_solicitud_partidas_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitud_partidas salud_farmacia_solicitud_partidas_solicitud_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitud_partidas
    ADD CONSTRAINT salud_farmacia_solicitud_partidas_solicitud_id_foreign FOREIGN KEY (solicitud_id) REFERENCES salud.farmacia_solicitudes(id) ON DELETE CASCADE;


--
-- Name: farmacia_solicitud_partidas salud_farmacia_solicitud_partidas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitud_partidas
    ADD CONSTRAINT salud_farmacia_solicitud_partidas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_almacen_solicitante_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_almacen_solicitante_id_foreign FOREIGN KEY (almacen_solicitante_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_almacen_surtidor_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_almacen_surtidor_id_foreign FOREIGN KEY (almacen_surtidor_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_aprobada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_aprobada_por_foreign FOREIGN KEY (aprobada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_autorizada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_autorizada_por_foreign FOREIGN KEY (autorizada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_cancelada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_cancelada_por_foreign FOREIGN KEY (cancelada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_consultorio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_consultorio_id_foreign FOREIGN KEY (consultorio_id) REFERENCES salud.consultorios(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_creada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_creada_por_foreign FOREIGN KEY (creada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_departamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_departamento_id_foreign FOREIGN KEY (departamento_id) REFERENCES public.rrhh_departamentos(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_enviada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_enviada_por_foreign FOREIGN KEY (enviada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_hospital_admision_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_hospital_admision_id_foreign FOREIGN KEY (hospital_admision_id) REFERENCES public.hospital_admisiones(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_quirofano_caso_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_quirofano_caso_id_foreign FOREIGN KEY (quirofano_caso_id) REFERENCES public.quirofano_casos(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_rechazada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_rechazada_por_foreign FOREIGN KEY (rechazada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_recibida_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_recibida_por_foreign FOREIGN KEY (recibida_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_solicitante_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_solicitante_user_id_foreign FOREIGN KEY (solicitante_user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_solicitud_origen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_solicitud_origen_id_foreign FOREIGN KEY (solicitud_origen_id) REFERENCES salud.farmacia_solicitudes(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_surtida_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_surtida_por_foreign FOREIGN KEY (surtida_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_urgencias_episodio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.farmacia_solicitudes
    ADD CONSTRAINT salud_farmacia_solicitudes_urgencias_episodio_id_foreign FOREIGN KEY (urgencias_episodio_id) REFERENCES public.urgencias_episodios(id) ON DELETE RESTRICT;


--
-- Name: firmas_avanzadas salud_firmas_avanzadas_certificado_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.firmas_avanzadas
    ADD CONSTRAINT salud_firmas_avanzadas_certificado_id_foreign FOREIGN KEY (certificado_id) REFERENCES salud.certificados_profesionales(id) ON DELETE RESTRICT;


--
-- Name: firmas_avanzadas salud_firmas_avanzadas_nota_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.firmas_avanzadas
    ADD CONSTRAINT salud_firmas_avanzadas_nota_id_foreign FOREIGN KEY (nota_id) REFERENCES salud.notas_clinicas(id) ON DELETE RESTRICT;


--
-- Name: firmas_avanzadas salud_firmas_avanzadas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.firmas_avanzadas
    ADD CONSTRAINT salud_firmas_avanzadas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: firmas_avanzadas salud_firmas_avanzadas_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.firmas_avanzadas
    ADD CONSTRAINT salud_firmas_avanzadas_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: hospital_cuidados salud_hospital_cuidados_admision_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.hospital_cuidados
    ADD CONSTRAINT salud_hospital_cuidados_admision_id_foreign FOREIGN KEY (admision_id) REFERENCES public.hospital_admisiones(id) ON DELETE CASCADE;


--
-- Name: hospital_cuidados salud_hospital_cuidados_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.hospital_cuidados
    ADD CONSTRAINT salud_hospital_cuidados_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: hospital_cuidados salud_hospital_cuidados_registrado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.hospital_cuidados
    ADD CONSTRAINT salud_hospital_cuidados_registrado_por_foreign FOREIGN KEY (registrado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: hospital_cuidados salud_hospital_cuidados_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.hospital_cuidados
    ADD CONSTRAINT salud_hospital_cuidados_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: interconsultas salud_interconsultas_cita_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.interconsultas
    ADD CONSTRAINT salud_interconsultas_cita_id_foreign FOREIGN KEY (cita_id) REFERENCES salud.agenda_citas(id) ON DELETE SET NULL;


--
-- Name: interconsultas salud_interconsultas_encuentro_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.interconsultas
    ADD CONSTRAINT salud_interconsultas_encuentro_id_foreign FOREIGN KEY (encuentro_id) REFERENCES salud.encuentros_clinicos(id) ON DELETE SET NULL;


--
-- Name: interconsultas salud_interconsultas_especialista_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.interconsultas
    ADD CONSTRAINT salud_interconsultas_especialista_id_foreign FOREIGN KEY (especialista_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: interconsultas salud_interconsultas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.interconsultas
    ADD CONSTRAINT salud_interconsultas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: interconsultas salud_interconsultas_solicitante_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.interconsultas
    ADD CONSTRAINT salud_interconsultas_solicitante_id_foreign FOREIGN KEY (solicitante_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: interconsultas salud_interconsultas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.interconsultas
    ADD CONSTRAINT salud_interconsultas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: lab_convenios salud_lab_convenios_tenant_id_estudio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_convenios
    ADD CONSTRAINT salud_lab_convenios_tenant_id_estudio_id_foreign FOREIGN KEY (tenant_id, estudio_id) REFERENCES salud.lab_estudios(tenant_id, id) ON DELETE CASCADE;


--
-- Name: lab_convenios salud_lab_convenios_tenant_id_proveedor_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_convenios
    ADD CONSTRAINT salud_lab_convenios_tenant_id_proveedor_id_foreign FOREIGN KEY (tenant_id, proveedor_id) REFERENCES salud.lab_proveedores(tenant_id, id) ON DELETE CASCADE;


--
-- Name: lab_estudios salud_lab_estudios_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_estudios
    ADD CONSTRAINT salud_lab_estudios_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: lab_muestras salud_lab_muestras_enviada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT salud_lab_muestras_enviada_por_foreign FOREIGN KEY (enviada_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: lab_muestras salud_lab_muestras_recibida_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT salud_lab_muestras_recibida_por_foreign FOREIGN KEY (recibida_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: lab_muestras salud_lab_muestras_tenant_id_muestra_origen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT salud_lab_muestras_tenant_id_muestra_origen_id_foreign FOREIGN KEY (tenant_id, muestra_origen_id) REFERENCES salud.lab_muestras(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: lab_muestras salud_lab_muestras_tenant_id_orden_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT salud_lab_muestras_tenant_id_orden_id_foreign FOREIGN KEY (tenant_id, orden_id) REFERENCES salud.lab_ordenes(tenant_id, id) ON DELETE CASCADE;


--
-- Name: lab_muestras salud_lab_muestras_tenant_id_partida_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT salud_lab_muestras_tenant_id_partida_id_foreign FOREIGN KEY (tenant_id, partida_id) REFERENCES salud.lab_orden_partidas(tenant_id, id) ON DELETE CASCADE;


--
-- Name: lab_muestras salud_lab_muestras_tomada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_muestras
    ADD CONSTRAINT salud_lab_muestras_tomada_por_foreign FOREIGN KEY (tomada_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: lab_orden_partidas salud_lab_orden_partidas_conciliado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_orden_partidas
    ADD CONSTRAINT salud_lab_orden_partidas_conciliado_por_foreign FOREIGN KEY (conciliado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: lab_orden_partidas salud_lab_orden_partidas_tenant_id_convenio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_orden_partidas
    ADD CONSTRAINT salud_lab_orden_partidas_tenant_id_convenio_id_foreign FOREIGN KEY (tenant_id, convenio_id) REFERENCES salud.lab_convenios(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: lab_orden_partidas salud_lab_orden_partidas_tenant_id_estudio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_orden_partidas
    ADD CONSTRAINT salud_lab_orden_partidas_tenant_id_estudio_id_foreign FOREIGN KEY (tenant_id, estudio_id) REFERENCES salud.lab_estudios(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: lab_orden_partidas salud_lab_orden_partidas_tenant_id_orden_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_orden_partidas
    ADD CONSTRAINT salud_lab_orden_partidas_tenant_id_orden_id_foreign FOREIGN KEY (tenant_id, orden_id) REFERENCES salud.lab_ordenes(tenant_id, id) ON DELETE CASCADE;


--
-- Name: lab_orden_partidas salud_lab_orden_partidas_tenant_id_proveedor_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_orden_partidas
    ADD CONSTRAINT salud_lab_orden_partidas_tenant_id_proveedor_id_foreign FOREIGN KEY (tenant_id, proveedor_id) REFERENCES salud.lab_proveedores(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: lab_ordenes salud_lab_ordenes_medico_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT salud_lab_ordenes_medico_id_foreign FOREIGN KEY (medico_id) REFERENCES salud.medicos(id) ON DELETE SET NULL;


--
-- Name: lab_ordenes salud_lab_ordenes_nota_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT salud_lab_ordenes_nota_id_foreign FOREIGN KEY (nota_id) REFERENCES salud.notas_clinicas(id) ON DELETE SET NULL;


--
-- Name: lab_ordenes salud_lab_ordenes_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT salud_lab_ordenes_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: lab_ordenes salud_lab_ordenes_solicitado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT salud_lab_ordenes_solicitado_por_foreign FOREIGN KEY (solicitado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: lab_ordenes salud_lab_ordenes_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT salud_lab_ordenes_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE SET NULL;


--
-- Name: lab_ordenes salud_lab_ordenes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_ordenes
    ADD CONSTRAINT salud_lab_ordenes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: lab_proveedores salud_lab_proveedores_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_proveedores
    ADD CONSTRAINT salud_lab_proveedores_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: lab_resultados salud_lab_resultados_capturado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_resultados
    ADD CONSTRAINT salud_lab_resultados_capturado_por_foreign FOREIGN KEY (capturado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: lab_resultados salud_lab_resultados_tenant_id_muestra_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_resultados
    ADD CONSTRAINT salud_lab_resultados_tenant_id_muestra_id_foreign FOREIGN KEY (tenant_id, muestra_id) REFERENCES salud.lab_muestras(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: lab_resultados salud_lab_resultados_tenant_id_orden_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_resultados
    ADD CONSTRAINT salud_lab_resultados_tenant_id_orden_id_foreign FOREIGN KEY (tenant_id, orden_id) REFERENCES salud.lab_ordenes(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: lab_resultados salud_lab_resultados_tenant_id_partida_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_resultados
    ADD CONSTRAINT salud_lab_resultados_tenant_id_partida_id_foreign FOREIGN KEY (tenant_id, partida_id) REFERENCES salud.lab_orden_partidas(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: lab_resultados salud_lab_resultados_validado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lab_resultados
    ADD CONSTRAINT salud_lab_resultados_validado_por_foreign FOREIGN KEY (validado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: liquidaciones_honorarios salud_liquidaciones_honorarios_aprobada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.liquidaciones_honorarios
    ADD CONSTRAINT salud_liquidaciones_honorarios_aprobada_por_foreign FOREIGN KEY (aprobada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: liquidaciones_honorarios salud_liquidaciones_honorarios_generada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.liquidaciones_honorarios
    ADD CONSTRAINT salud_liquidaciones_honorarios_generada_por_foreign FOREIGN KEY (generada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: liquidaciones_honorarios salud_liquidaciones_honorarios_pagada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.liquidaciones_honorarios
    ADD CONSTRAINT salud_liquidaciones_honorarios_pagada_por_foreign FOREIGN KEY (pagada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: liquidaciones_honorarios salud_liquidaciones_honorarios_profesional_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.liquidaciones_honorarios
    ADD CONSTRAINT salud_liquidaciones_honorarios_profesional_id_foreign FOREIGN KEY (profesional_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: liquidaciones_honorarios salud_liquidaciones_honorarios_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.liquidaciones_honorarios
    ADD CONSTRAINT salud_liquidaciones_honorarios_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: lotes_medicamentos salud_lotes_medicamentos_almacen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lotes_medicamentos
    ADD CONSTRAINT salud_lotes_medicamentos_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE SET NULL;


--
-- Name: lotes_medicamentos salud_lotes_medicamentos_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lotes_medicamentos
    ADD CONSTRAINT salud_lotes_medicamentos_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id) ON DELETE CASCADE;


--
-- Name: lotes_medicamentos salud_lotes_medicamentos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.lotes_medicamentos
    ADD CONSTRAINT salud_lotes_medicamentos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: medicamento_categorias salud_medicamento_categorias_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicamento_categorias
    ADD CONSTRAINT salud_medicamento_categorias_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: medicamentos salud_medicamentos_iva_validado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicamentos
    ADD CONSTRAINT salud_medicamentos_iva_validado_por_foreign FOREIGN KEY (iva_validado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: medicamentos salud_medicamentos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicamentos
    ADD CONSTRAINT salud_medicamentos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: medicos salud_medicos_empleado_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicos
    ADD CONSTRAINT salud_medicos_empleado_id_foreign FOREIGN KEY (empleado_id) REFERENCES public.rrhh_empleados(id) ON DELETE SET NULL;


--
-- Name: medicos salud_medicos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.medicos
    ADD CONSTRAINT salud_medicos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: message_consents salud_message_consents_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.message_consents
    ADD CONSTRAINT salud_message_consents_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: message_consents salud_message_consents_recorded_by_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.message_consents
    ADD CONSTRAINT salud_message_consents_recorded_by_foreign FOREIGN KEY (recorded_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: message_consents salud_message_consents_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.message_consents
    ADD CONSTRAINT salud_message_consents_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: notas_clinicas salud_notas_clinicas_autor_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.notas_clinicas
    ADD CONSTRAINT salud_notas_clinicas_autor_id_foreign FOREIGN KEY (autor_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: notas_clinicas salud_notas_clinicas_encuentro_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.notas_clinicas
    ADD CONSTRAINT salud_notas_clinicas_encuentro_id_foreign FOREIGN KEY (encuentro_id) REFERENCES salud.encuentros_clinicos(id) ON DELETE CASCADE;


--
-- Name: notas_clinicas salud_notas_clinicas_firmada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.notas_clinicas
    ADD CONSTRAINT salud_notas_clinicas_firmada_por_foreign FOREIGN KEY (firmada_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: notas_clinicas salud_notas_clinicas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.notas_clinicas
    ADD CONSTRAINT salud_notas_clinicas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: notas_clinicas salud_notas_clinicas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.notas_clinicas
    ADD CONSTRAINT salud_notas_clinicas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: pacientes salud_pacientes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pacientes
    ADD CONSTRAINT salud_pacientes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: paquete_partidas salud_paquete_partidas_articulo_general_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquete_partidas
    ADD CONSTRAINT salud_paquete_partidas_articulo_general_id_foreign FOREIGN KEY (articulo_general_id) REFERENCES public.articulos_generales(id) ON DELETE RESTRICT;


--
-- Name: paquete_partidas salud_paquete_partidas_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquete_partidas
    ADD CONSTRAINT salud_paquete_partidas_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id) ON DELETE RESTRICT;


--
-- Name: paquete_partidas salud_paquete_partidas_paquete_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquete_partidas
    ADD CONSTRAINT salud_paquete_partidas_paquete_id_foreign FOREIGN KEY (paquete_id) REFERENCES salud.paquetes(id) ON DELETE RESTRICT;


--
-- Name: paquete_partidas salud_paquete_partidas_servicio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquete_partidas
    ADD CONSTRAINT salud_paquete_partidas_servicio_id_foreign FOREIGN KEY (servicio_id) REFERENCES salud.servicios(id) ON DELETE RESTRICT;


--
-- Name: paquete_partidas salud_paquete_partidas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquete_partidas
    ADD CONSTRAINT salud_paquete_partidas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: paquetes salud_paquetes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.paquetes
    ADD CONSTRAINT salud_paquetes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: payment_orders salud_payment_orders_cobro_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.payment_orders
    ADD CONSTRAINT salud_payment_orders_cobro_id_foreign FOREIGN KEY (cobro_id) REFERENCES salud.cobros(id) ON DELETE RESTRICT;


--
-- Name: payment_orders salud_payment_orders_connection_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.payment_orders
    ADD CONSTRAINT salud_payment_orders_connection_id_foreign FOREIGN KEY (connection_id) REFERENCES salud.clinic_connections(id) ON DELETE RESTRICT;


--
-- Name: payment_orders salud_payment_orders_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.payment_orders
    ADD CONSTRAINT salud_payment_orders_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: payment_orders salud_payment_orders_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.payment_orders
    ADD CONSTRAINT salud_payment_orders_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: perfil_documento_tipos salud_perfil_documento_tipos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documento_tipos
    ADD CONSTRAINT salud_perfil_documento_tipos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: perfil_documentos salud_perfil_documentos_perfil_profesional_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documentos
    ADD CONSTRAINT salud_perfil_documentos_perfil_profesional_id_foreign FOREIGN KEY (perfil_profesional_id) REFERENCES salud.perfiles_profesionales(id) ON DELETE CASCADE;


--
-- Name: perfil_documentos salud_perfil_documentos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documentos
    ADD CONSTRAINT salud_perfil_documentos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: perfil_documentos salud_perfil_documentos_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documentos
    ADD CONSTRAINT salud_perfil_documentos_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: perfil_documentos salud_perfil_documentos_verificado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfil_documentos
    ADD CONSTRAINT salud_perfil_documentos_verificado_por_foreign FOREIGN KEY (verificado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: perfiles_profesionales salud_perfiles_profesionales_consultorio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_profesionales
    ADD CONSTRAINT salud_perfiles_profesionales_consultorio_id_foreign FOREIGN KEY (consultorio_id) REFERENCES salud.consultorios(id) ON DELETE SET NULL;


--
-- Name: perfiles_profesionales salud_perfiles_profesionales_especialidad_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_profesionales
    ADD CONSTRAINT salud_perfiles_profesionales_especialidad_id_foreign FOREIGN KEY (especialidad_id) REFERENCES salud.especialidades_medicas(id) ON DELETE SET NULL;


--
-- Name: perfiles_profesionales salud_perfiles_profesionales_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_profesionales
    ADD CONSTRAINT salud_perfiles_profesionales_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: perfiles_profesionales salud_perfiles_profesionales_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_profesionales
    ADD CONSTRAINT salud_perfiles_profesionales_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: perfiles_solicitud salud_perfiles_solicitud_departamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_solicitud
    ADD CONSTRAINT salud_perfiles_solicitud_departamento_id_foreign FOREIGN KEY (departamento_id) REFERENCES public.rrhh_departamentos(id) ON DELETE RESTRICT;


--
-- Name: perfiles_solicitud salud_perfiles_solicitud_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.perfiles_solicitud
    ADD CONSTRAINT salud_perfiles_solicitud_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: pos_devolucion_partidas salud_pos_devolucion_partidas_devolucion_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devolucion_partidas
    ADD CONSTRAINT salud_pos_devolucion_partidas_devolucion_id_foreign FOREIGN KEY (devolucion_id) REFERENCES salud.pos_devoluciones(id) ON DELETE RESTRICT;


--
-- Name: pos_devolucion_partidas salud_pos_devolucion_partidas_partida_venta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devolucion_partidas
    ADD CONSTRAINT salud_pos_devolucion_partidas_partida_venta_id_foreign FOREIGN KEY (partida_venta_id) REFERENCES salud.pos_venta_partidas(id) ON DELETE RESTRICT;


--
-- Name: pos_devolucion_partidas salud_pos_devolucion_partidas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devolucion_partidas
    ADD CONSTRAINT salud_pos_devolucion_partidas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: pos_devoluciones salud_pos_devoluciones_autorizada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devoluciones
    ADD CONSTRAINT salud_pos_devoluciones_autorizada_por_foreign FOREIGN KEY (autorizada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: pos_devoluciones salud_pos_devoluciones_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devoluciones
    ADD CONSTRAINT salud_pos_devoluciones_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: pos_devoluciones salud_pos_devoluciones_turno_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devoluciones
    ADD CONSTRAINT salud_pos_devoluciones_turno_id_foreign FOREIGN KEY (turno_id) REFERENCES salud.pos_turnos(id) ON DELETE RESTRICT;


--
-- Name: pos_devoluciones salud_pos_devoluciones_venta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_devoluciones
    ADD CONSTRAINT salud_pos_devoluciones_venta_id_foreign FOREIGN KEY (venta_id) REFERENCES salud.pos_ventas(id) ON DELETE RESTRICT;


--
-- Name: pos_turnos salud_pos_turnos_abierto_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_turnos
    ADD CONSTRAINT salud_pos_turnos_abierto_por_foreign FOREIGN KEY (abierto_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: pos_turnos salud_pos_turnos_almacen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_turnos
    ADD CONSTRAINT salud_pos_turnos_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: pos_turnos salud_pos_turnos_cerrado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_turnos
    ADD CONSTRAINT salud_pos_turnos_cerrado_por_foreign FOREIGN KEY (cerrado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: pos_turnos salud_pos_turnos_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_turnos
    ADD CONSTRAINT salud_pos_turnos_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE RESTRICT;


--
-- Name: pos_turnos salud_pos_turnos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_turnos
    ADD CONSTRAINT salud_pos_turnos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: pos_venta_partidas salud_pos_venta_partidas_articulo_general_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_venta_partidas
    ADD CONSTRAINT salud_pos_venta_partidas_articulo_general_id_foreign FOREIGN KEY (articulo_general_id) REFERENCES public.articulos_generales(id) ON DELETE RESTRICT;


--
-- Name: pos_venta_partidas salud_pos_venta_partidas_existencia_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_venta_partidas
    ADD CONSTRAINT salud_pos_venta_partidas_existencia_id_foreign FOREIGN KEY (existencia_id) REFERENCES public.almacen_general_existencias(id) ON DELETE RESTRICT;


--
-- Name: pos_venta_partidas salud_pos_venta_partidas_lote_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_venta_partidas
    ADD CONSTRAINT salud_pos_venta_partidas_lote_id_foreign FOREIGN KEY (lote_id) REFERENCES salud.lotes_medicamentos(id) ON DELETE RESTRICT;


--
-- Name: pos_venta_partidas salud_pos_venta_partidas_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_venta_partidas
    ADD CONSTRAINT salud_pos_venta_partidas_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id) ON DELETE RESTRICT;


--
-- Name: pos_venta_partidas salud_pos_venta_partidas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_venta_partidas
    ADD CONSTRAINT salud_pos_venta_partidas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: pos_venta_partidas salud_pos_venta_partidas_venta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_venta_partidas
    ADD CONSTRAINT salud_pos_venta_partidas_venta_id_foreign FOREIGN KEY (venta_id) REFERENCES salud.pos_ventas(id) ON DELETE RESTRICT;


--
-- Name: pos_ventas salud_pos_ventas_almacen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: pos_ventas salud_pos_ventas_cancelada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_cancelada_por_foreign FOREIGN KEY (cancelada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: pos_ventas salud_pos_ventas_cobro_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_cobro_id_foreign FOREIGN KEY (cobro_id) REFERENCES salud.cobros(id) ON DELETE RESTRICT;


--
-- Name: pos_ventas salud_pos_ventas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE RESTRICT;


--
-- Name: pos_ventas salud_pos_ventas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: pos_ventas salud_pos_ventas_turno_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_turno_id_foreign FOREIGN KEY (turno_id) REFERENCES salud.pos_turnos(id) ON DELETE RESTRICT;


--
-- Name: pos_ventas salud_pos_ventas_vendedor_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.pos_ventas
    ADD CONSTRAINT salud_pos_ventas_vendedor_id_foreign FOREIGN KEY (vendedor_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: print_agents salud_print_agents_edge_device_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.print_agents
    ADD CONSTRAINT salud_print_agents_edge_device_id_foreign FOREIGN KEY (edge_device_id) REFERENCES salud.edge_devices(id) ON DELETE RESTRICT;


--
-- Name: print_agents salud_print_agents_sucursal_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.print_agents
    ADD CONSTRAINT salud_print_agents_sucursal_id_foreign FOREIGN KEY (sucursal_id) REFERENCES public.sucursales(id) ON DELETE RESTRICT;


--
-- Name: print_agents salud_print_agents_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.print_agents
    ADD CONSTRAINT salud_print_agents_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: receta_cierres salud_receta_cierres_realizado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_cierres
    ADD CONSTRAINT salud_receta_cierres_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: receta_cierres salud_receta_cierres_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_cierres
    ADD CONSTRAINT salud_receta_cierres_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: receta_cierres salud_receta_cierres_tenant_id_solicitud_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_cierres
    ADD CONSTRAINT salud_receta_cierres_tenant_id_solicitud_id_foreign FOREIGN KEY (tenant_id, solicitud_id) REFERENCES salud.receta_solicitudes(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: receta_cierres salud_receta_cierres_tenant_id_sustituta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_cierres
    ADD CONSTRAINT salud_receta_cierres_tenant_id_sustituta_id_foreign FOREIGN KEY (tenant_id, sustituta_id) REFERENCES salud.receta_solicitudes(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: receta_entregas salud_receta_entregas_almacen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_entregas
    ADD CONSTRAINT salud_receta_entregas_almacen_id_foreign FOREIGN KEY (almacen_id) REFERENCES salud.farmacia_almacenes(id) ON DELETE RESTRICT;


--
-- Name: receta_entregas salud_receta_entregas_entrega_origen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_entregas
    ADD CONSTRAINT salud_receta_entregas_entrega_origen_id_foreign FOREIGN KEY (entrega_origen_id) REFERENCES salud.receta_entregas(id) ON DELETE RESTRICT;


--
-- Name: receta_entregas salud_receta_entregas_movimiento_origen_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_entregas
    ADD CONSTRAINT salud_receta_entregas_movimiento_origen_id_foreign FOREIGN KEY (movimiento_origen_id) REFERENCES salud.farmacia_movimientos(id) ON DELETE RESTRICT;


--
-- Name: receta_entregas salud_receta_entregas_realizado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_entregas
    ADD CONSTRAINT salud_receta_entregas_realizado_por_foreign FOREIGN KEY (realizado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: receta_entregas salud_receta_entregas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_entregas
    ADD CONSTRAINT salud_receta_entregas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: receta_entregas salud_receta_entregas_tenant_id_solicitud_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_entregas
    ADD CONSTRAINT salud_receta_entregas_tenant_id_solicitud_id_foreign FOREIGN KEY (tenant_id, solicitud_id) REFERENCES salud.receta_solicitudes(tenant_id, id) ON DELETE RESTRICT;


--
-- Name: receta_medicamento salud_receta_medicamento_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_medicamento
    ADD CONSTRAINT salud_receta_medicamento_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id);


--
-- Name: receta_medicamento salud_receta_medicamento_receta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_medicamento
    ADD CONSTRAINT salud_receta_medicamento_receta_id_foreign FOREIGN KEY (receta_id) REFERENCES salud.recetas(id) ON DELETE CASCADE;


--
-- Name: receta_solicitudes salud_receta_solicitudes_enviada_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_solicitudes
    ADD CONSTRAINT salud_receta_solicitudes_enviada_por_foreign FOREIGN KEY (enviada_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: receta_solicitudes salud_receta_solicitudes_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.receta_solicitudes
    ADD CONSTRAINT salud_receta_solicitudes_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: recetas salud_recetas_consulta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recetas
    ADD CONSTRAINT salud_recetas_consulta_id_foreign FOREIGN KEY (consulta_id) REFERENCES salud.consultas(id);


--
-- Name: recetas salud_recetas_medico_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recetas
    ADD CONSTRAINT salud_recetas_medico_id_foreign FOREIGN KEY (medico_id) REFERENCES salud.medicos(id);


--
-- Name: recetas salud_recetas_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recetas
    ADD CONSTRAINT salud_recetas_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id);


--
-- Name: recetas salud_recetas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recetas
    ADD CONSTRAINT salud_recetas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: recurso_asignaciones salud_recurso_asignaciones_asignado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recurso_asignaciones
    ADD CONSTRAINT salud_recurso_asignaciones_asignado_por_foreign FOREIGN KEY (asignado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: recurso_asignaciones salud_recurso_asignaciones_consultorio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recurso_asignaciones
    ADD CONSTRAINT salud_recurso_asignaciones_consultorio_id_foreign FOREIGN KEY (consultorio_id) REFERENCES salud.consultorios(id) ON DELETE RESTRICT;


--
-- Name: recurso_asignaciones salud_recurso_asignaciones_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recurso_asignaciones
    ADD CONSTRAINT salud_recurso_asignaciones_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: recurso_asignaciones salud_recurso_asignaciones_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.recurso_asignaciones
    ADD CONSTRAINT salud_recurso_asignaciones_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: revisiones_juridicas salud_revisiones_juridicas_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.revisiones_juridicas
    ADD CONSTRAINT salud_revisiones_juridicas_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: revisiones_juridicas salud_revisiones_juridicas_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.revisiones_juridicas
    ADD CONSTRAINT salud_revisiones_juridicas_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: sellos_tiempo_clinicos salud_sellos_tiempo_clinicos_firma_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.sellos_tiempo_clinicos
    ADD CONSTRAINT salud_sellos_tiempo_clinicos_firma_id_foreign FOREIGN KEY (firma_id) REFERENCES salud.firmas_avanzadas(id) ON DELETE RESTRICT;


--
-- Name: sellos_tiempo_clinicos salud_sellos_tiempo_clinicos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.sellos_tiempo_clinicos
    ADD CONSTRAINT salud_sellos_tiempo_clinicos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: sellos_tiempo_clinicos salud_sellos_tiempo_clinicos_user_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.sellos_tiempo_clinicos
    ADD CONSTRAINT salud_sellos_tiempo_clinicos_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: servicio_insumos salud_servicio_insumos_articulo_general_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_insumos
    ADD CONSTRAINT salud_servicio_insumos_articulo_general_id_foreign FOREIGN KEY (articulo_general_id) REFERENCES public.articulos_generales(id) ON DELETE RESTRICT;


--
-- Name: servicio_insumos salud_servicio_insumos_medicamento_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_insumos
    ADD CONSTRAINT salud_servicio_insumos_medicamento_id_foreign FOREIGN KEY (medicamento_id) REFERENCES salud.medicamentos(id) ON DELETE RESTRICT;


--
-- Name: servicio_insumos salud_servicio_insumos_servicio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_insumos
    ADD CONSTRAINT salud_servicio_insumos_servicio_id_foreign FOREIGN KEY (servicio_id) REFERENCES salud.servicios(id) ON DELETE CASCADE;


--
-- Name: servicio_insumos salud_servicio_insumos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_insumos
    ADD CONSTRAINT salud_servicio_insumos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: servicio_insumos salud_servicio_insumos_unidad_medida_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_insumos
    ADD CONSTRAINT salud_servicio_insumos_unidad_medida_id_foreign FOREIGN KEY (unidad_medida_id) REFERENCES public.catalogo_unidades_medida(id) ON DELETE SET NULL;


--
-- Name: servicio_precios salud_servicio_precios_cambiado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_precios
    ADD CONSTRAINT salud_servicio_precios_cambiado_por_foreign FOREIGN KEY (cambiado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: servicio_precios salud_servicio_precios_servicio_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_precios
    ADD CONSTRAINT salud_servicio_precios_servicio_id_foreign FOREIGN KEY (servicio_id) REFERENCES salud.servicios(id) ON DELETE RESTRICT;


--
-- Name: servicio_precios salud_servicio_precios_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_precios
    ADD CONSTRAINT salud_servicio_precios_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: servicio_tipos salud_servicio_tipos_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicio_tipos
    ADD CONSTRAINT salud_servicio_tipos_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: servicios salud_servicios_iva_validado_por_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicios
    ADD CONSTRAINT salud_servicios_iva_validado_por_foreign FOREIGN KEY (iva_validado_por) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: servicios salud_servicios_tenant_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.servicios
    ADD CONSTRAINT salud_servicios_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE RESTRICT;


--
-- Name: signos_vitales salud_signos_vitales_consulta_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.signos_vitales
    ADD CONSTRAINT salud_signos_vitales_consulta_id_foreign FOREIGN KEY (consulta_id) REFERENCES salud.consultas(id) ON DELETE CASCADE;


--
-- Name: signos_vitales salud_signos_vitales_paciente_id_foreign; Type: FK CONSTRAINT; Schema: salud; Owner: -
--

ALTER TABLE ONLY salud.signos_vitales
    ADD CONSTRAINT salud_signos_vitales_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE CASCADE;


--
-- Name: access_exceptions security_access_exceptions_aprobado_por_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.access_exceptions
    ADD CONSTRAINT security_access_exceptions_aprobado_por_foreign FOREIGN KEY (aprobado_por) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: access_exceptions security_access_exceptions_tenant_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.access_exceptions
    ADD CONSTRAINT security_access_exceptions_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: access_exceptions security_access_exceptions_user_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.access_exceptions
    ADD CONSTRAINT security_access_exceptions_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: break_glass_accesses security_break_glass_accesses_paciente_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.break_glass_accesses
    ADD CONSTRAINT security_break_glass_accesses_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE CASCADE;


--
-- Name: break_glass_accesses security_break_glass_accesses_tenant_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.break_glass_accesses
    ADD CONSTRAINT security_break_glass_accesses_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: break_glass_accesses security_break_glass_accesses_user_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.break_glass_accesses
    ADD CONSTRAINT security_break_glass_accesses_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: data_access_log security_data_access_log_paciente_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_access_log
    ADD CONSTRAINT security_data_access_log_paciente_id_foreign FOREIGN KEY (paciente_id) REFERENCES salud.pacientes(id) ON DELETE SET NULL;


--
-- Name: data_access_log security_data_access_log_tenant_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_access_log
    ADD CONSTRAINT security_data_access_log_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: data_access_log security_data_access_log_user_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_access_log
    ADD CONSTRAINT security_data_access_log_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: data_exports security_data_exports_aprobador_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_exports
    ADD CONSTRAINT security_data_exports_aprobador_id_foreign FOREIGN KEY (aprobador_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: data_exports security_data_exports_solicitante_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_exports
    ADD CONSTRAINT security_data_exports_solicitante_id_foreign FOREIGN KEY (solicitante_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: data_exports security_data_exports_tenant_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.data_exports
    ADD CONSTRAINT security_data_exports_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: query_policies security_query_policies_tenant_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.query_policies
    ADD CONSTRAINT security_query_policies_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: query_policies security_query_policies_user_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.query_policies
    ADD CONSTRAINT security_query_policies_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: registered_devices security_registered_devices_approved_by_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.registered_devices
    ADD CONSTRAINT security_registered_devices_approved_by_foreign FOREIGN KEY (approved_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: registered_devices security_registered_devices_tenant_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.registered_devices
    ADD CONSTRAINT security_registered_devices_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: registered_devices security_registered_devices_user_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.registered_devices
    ADD CONSTRAINT security_registered_devices_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: tenant_access_policies security_tenant_access_policies_tenant_id_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.tenant_access_policies
    ADD CONSTRAINT security_tenant_access_policies_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: tenant_access_policies security_tenant_access_policies_updated_by_foreign; Type: FK CONSTRAINT; Schema: security; Owner: -
--

ALTER TABLE ONLY security.tenant_access_policies
    ADD CONSTRAINT security_tenant_access_policies_updated_by_foreign FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: almacen_categorias; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.almacen_categorias ENABLE ROW LEVEL SECURITY;

--
-- Name: almacen_general_existencias; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.almacen_general_existencias ENABLE ROW LEVEL SECURITY;

--
-- Name: almacen_general_movimientos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.almacen_general_movimientos ENABLE ROW LEVEL SECURITY;

--
-- Name: articulos_generales; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.articulos_generales ENABLE ROW LEVEL SECURITY;

--
-- Name: catalogo_unidades_medida; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.catalogo_unidades_medida ENABLE ROW LEVEL SECURITY;

--
-- Name: cliente_documentos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.cliente_documentos ENABLE ROW LEVEL SECURITY;

--
-- Name: clientes; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.clientes ENABLE ROW LEVEL SECURITY;

--
-- Name: cuenta_movimientos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.cuenta_movimientos ENABLE ROW LEVEL SECURITY;

--
-- Name: cuenta_pagos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.cuenta_pagos ENABLE ROW LEVEL SECURITY;

--
-- Name: cuentas_paciente; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.cuentas_paciente ENABLE ROW LEVEL SECURITY;

--
-- Name: diagnostico_ordenes; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.diagnostico_ordenes ENABLE ROW LEVEL SECURITY;

--
-- Name: diagnostico_resultados; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.diagnostico_resultados ENABLE ROW LEVEL SECURITY;

--
-- Name: facturacion_comprobantes; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.facturacion_comprobantes ENABLE ROW LEVEL SECURITY;

--
-- Name: facturacion_csd; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.facturacion_csd ENABLE ROW LEVEL SECURITY;

--
-- Name: gobierno_acciones_correctivas; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.gobierno_acciones_correctivas ENABLE ROW LEVEL SECURITY;

--
-- Name: gobierno_evidencias; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.gobierno_evidencias ENABLE ROW LEVEL SECURITY;

--
-- Name: gobierno_registros; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.gobierno_registros ENABLE ROW LEVEL SECURITY;

--
-- Name: hospital_admisiones; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.hospital_admisiones ENABLE ROW LEVEL SECURITY;

--
-- Name: hospital_camas; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.hospital_camas ENABLE ROW LEVEL SECURITY;

--
-- Name: hospital_traslados; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.hospital_traslados ENABLE ROW LEVEL SECURITY;

--
-- Name: integracion_eventos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.integracion_eventos ENABLE ROW LEVEL SECURITY;

--
-- Name: licencias; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.licencias ENABLE ROW LEVEL SECURITY;

--
-- Name: modulo_tenant; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.modulo_tenant ENABLE ROW LEVEL SECURITY;

--
-- Name: nomina_conceptos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.nomina_conceptos ENABLE ROW LEVEL SECURITY;

--
-- Name: nomina_corridas; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.nomina_corridas ENABLE ROW LEVEL SECURITY;

--
-- Name: nomina_documentos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.nomina_documentos ENABLE ROW LEVEL SECURITY;

--
-- Name: nomina_partidas; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.nomina_partidas ENABLE ROW LEVEL SECURITY;

--
-- Name: nomina_periodos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.nomina_periodos ENABLE ROW LEVEL SECURITY;

--
-- Name: notifications; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.notifications ENABLE ROW LEVEL SECURITY;

--
-- Name: permisos_temporales; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.permisos_temporales ENABLE ROW LEVEL SECURITY;

--
-- Name: cliente_documentos public_cliente_documentos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_cliente_documentos_tenant_isolation ON public.cliente_documentos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: clientes public_clientes_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_clientes_tenant_isolation ON public.clientes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: cuenta_movimientos public_cuenta_movimientos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_cuenta_movimientos_tenant_isolation ON public.cuenta_movimientos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: cuenta_pagos public_cuenta_pagos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_cuenta_pagos_tenant_isolation ON public.cuenta_pagos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: cuentas_paciente public_cuentas_paciente_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_cuentas_paciente_tenant_isolation ON public.cuentas_paciente USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: diagnostico_ordenes public_diagnostico_ordenes_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_diagnostico_ordenes_tenant_isolation ON public.diagnostico_ordenes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: diagnostico_resultados public_diagnostico_resultados_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_diagnostico_resultados_tenant_isolation ON public.diagnostico_resultados USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: facturacion_comprobantes public_facturacion_comprobantes_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_facturacion_comprobantes_tenant_isolation ON public.facturacion_comprobantes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: facturacion_csd public_facturacion_csd_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_facturacion_csd_tenant_isolation ON public.facturacion_csd USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: gobierno_acciones_correctivas public_gobierno_acciones_correctivas_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_gobierno_acciones_correctivas_tenant_isolation ON public.gobierno_acciones_correctivas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: gobierno_evidencias public_gobierno_evidencias_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_gobierno_evidencias_tenant_isolation ON public.gobierno_evidencias USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: gobierno_registros public_gobierno_registros_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_gobierno_registros_tenant_isolation ON public.gobierno_registros USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: hospital_admisiones public_hospital_admisiones_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_hospital_admisiones_tenant_isolation ON public.hospital_admisiones USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: hospital_camas public_hospital_camas_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_hospital_camas_tenant_isolation ON public.hospital_camas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: hospital_traslados public_hospital_traslados_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_hospital_traslados_tenant_isolation ON public.hospital_traslados USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: integracion_eventos public_integracion_eventos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_integracion_eventos_tenant_isolation ON public.integracion_eventos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: licencias public_licencias_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_licencias_tenant_isolation ON public.licencias USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: modulo_tenant public_modulo_tenant_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_modulo_tenant_tenant_isolation ON public.modulo_tenant USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: nomina_conceptos public_nomina_conceptos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_nomina_conceptos_tenant_isolation ON public.nomina_conceptos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: nomina_corridas public_nomina_corridas_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_nomina_corridas_tenant_isolation ON public.nomina_corridas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: nomina_documentos public_nomina_documentos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_nomina_documentos_tenant_isolation ON public.nomina_documentos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: nomina_partidas public_nomina_partidas_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_nomina_partidas_tenant_isolation ON public.nomina_partidas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: nomina_periodos public_nomina_periodos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_nomina_periodos_tenant_isolation ON public.nomina_periodos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: quirofano_casos public_quirofano_casos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_quirofano_casos_tenant_isolation ON public.quirofano_casos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_acciones_riesgo public_rrhh_acciones_riesgo_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_acciones_riesgo_tenant_isolation ON public.rrhh_acciones_riesgo USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_asistencias public_rrhh_asistencias_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_asistencias_tenant_isolation ON public.rrhh_asistencias USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_contratos public_rrhh_contratos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_contratos_tenant_isolation ON public.rrhh_contratos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_cuentas_bancarias public_rrhh_cuentas_bancarias_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_cuentas_bancarias_tenant_isolation ON public.rrhh_cuentas_bancarias USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_departamentos public_rrhh_departamentos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_departamentos_tenant_isolation ON public.rrhh_departamentos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_documentos public_rrhh_documentos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_documentos_tenant_isolation ON public.rrhh_documentos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_empleados public_rrhh_empleados_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_empleados_tenant_isolation ON public.rrhh_empleados USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_incapacidades public_rrhh_incapacidades_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_incapacidades_tenant_isolation ON public.rrhh_incapacidades USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_movimientos_laborales public_rrhh_movimientos_laborales_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_movimientos_laborales_tenant_isolation ON public.rrhh_movimientos_laborales USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_permisos public_rrhh_permisos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_permisos_tenant_isolation ON public.rrhh_permisos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_puestos public_rrhh_puestos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_puestos_tenant_isolation ON public.rrhh_puestos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_riesgos_trabajo public_rrhh_riesgos_trabajo_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_riesgos_trabajo_tenant_isolation ON public.rrhh_riesgos_trabajo USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_saldos_vacaciones public_rrhh_saldos_vacaciones_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_saldos_vacaciones_tenant_isolation ON public.rrhh_saldos_vacaciones USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: rrhh_turnos public_rrhh_turnos_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_rrhh_turnos_tenant_isolation ON public.rrhh_turnos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: security_audit_events public_security_audit_events_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_security_audit_events_tenant_isolation ON public.security_audit_events USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: sucursales public_sucursales_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_sucursales_tenant_isolation ON public.sucursales USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: tenant_settings public_tenant_settings_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_tenant_settings_tenant_isolation ON public.tenant_settings USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: urgencias_episodios public_urgencias_episodios_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_urgencias_episodios_tenant_isolation ON public.urgencias_episodios USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: users public_users_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY public_users_tenant_isolation ON public.users USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text) OR (id = (NULLIF(current_setting('app.current_user_id'::text, true), ''::text))::bigint))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text) OR ((id = (NULLIF(current_setting('app.current_user_id'::text, true), ''::text))::bigint) AND (tenant_id IS NULL))));


--
-- Name: quirofano_casos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.quirofano_casos ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_acciones_riesgo; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_acciones_riesgo ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_asistencias; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_asistencias ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_contratos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_contratos ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_cuentas_bancarias; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_cuentas_bancarias ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_departamentos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_departamentos ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_documentos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_documentos ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_empleados; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_empleados ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_incapacidades; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_incapacidades ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_movimientos_laborales; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_movimientos_laborales ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_permisos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_permisos ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_puestos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_puestos ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_riesgos_trabajo; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_riesgos_trabajo ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_saldos_vacaciones; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_saldos_vacaciones ENABLE ROW LEVEL SECURITY;

--
-- Name: rrhh_turnos; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.rrhh_turnos ENABLE ROW LEVEL SECURITY;

--
-- Name: security_audit_events; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.security_audit_events ENABLE ROW LEVEL SECURITY;

--
-- Name: sucursales; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.sucursales ENABLE ROW LEVEL SECURITY;

--
-- Name: suscripciones; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.suscripciones ENABLE ROW LEVEL SECURITY;

--
-- Name: suscripciones suscripciones_tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY suscripciones_tenant_isolation ON public.suscripciones USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: almacen_categorias tenant_catalog_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON public.almacen_categorias USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: catalogo_unidades_medida tenant_catalog_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON public.catalogo_unidades_medida USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: almacen_general_existencias tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY tenant_isolation ON public.almacen_general_existencias USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: almacen_general_movimientos tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY tenant_isolation ON public.almacen_general_movimientos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: articulos_generales tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY tenant_isolation ON public.articulos_generales USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: notifications tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY tenant_isolation ON public.notifications USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: permisos_temporales tenant_isolation; Type: POLICY; Schema: public; Owner: -
--

CREATE POLICY tenant_isolation ON public.permisos_temporales USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: tenant_settings; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.tenant_settings ENABLE ROW LEVEL SECURITY;

--
-- Name: urgencias_episodios; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.urgencias_episodios ENABLE ROW LEVEL SECURITY;

--
-- Name: users; Type: ROW SECURITY; Schema: public; Owner: -
--

ALTER TABLE public.users ENABLE ROW LEVEL SECURITY;

--
-- Name: agenda_asistentes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.agenda_asistentes ENABLE ROW LEVEL SECURITY;

--
-- Name: agenda_citas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.agenda_citas ENABLE ROW LEVEL SECURITY;

--
-- Name: agenda_disponibilidades; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.agenda_disponibilidades ENABLE ROW LEVEL SECURITY;

--
-- Name: autorizaciones; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.autorizaciones ENABLE ROW LEVEL SECURITY;

--
-- Name: certificados_profesionales; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.certificados_profesionales ENABLE ROW LEVEL SECURITY;

--
-- Name: checador_correcciones; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.checador_correcciones ENABLE ROW LEVEL SECURITY;

--
-- Name: checador_dispositivos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.checador_dispositivos ENABLE ROW LEVEL SECURITY;

--
-- Name: checador_horas_extra; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.checador_horas_extra ENABLE ROW LEVEL SECURITY;

--
-- Name: checador_marcajes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.checador_marcajes ENABLE ROW LEVEL SECURITY;

--
-- Name: citas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.citas ENABLE ROW LEVEL SECURITY;

--
-- Name: clinic_connections; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.clinic_connections ENABLE ROW LEVEL SECURITY;

--
-- Name: clinic_messages; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.clinic_messages ENABLE ROW LEVEL SECURITY;

--
-- Name: clinic_print_jobs; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.clinic_print_jobs ENABLE ROW LEVEL SECURITY;

--
-- Name: clinic_printers; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.clinic_printers ENABLE ROW LEVEL SECURITY;

--
-- Name: clinical_archives; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.clinical_archives ENABLE ROW LEVEL SECURITY;

--
-- Name: cobros; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.cobros ENABLE ROW LEVEL SECURITY;

--
-- Name: comisiones_bancarias; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.comisiones_bancarias ENABLE ROW LEVEL SECURITY;

--
-- Name: compras_orden_items; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.compras_orden_items ENABLE ROW LEVEL SECURITY;

--
-- Name: compras_ordenes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.compras_ordenes ENABLE ROW LEVEL SECURITY;

--
-- Name: compras_proveedores; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.compras_proveedores ENABLE ROW LEVEL SECURITY;

--
-- Name: compras_usuario_almacenes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.compras_usuario_almacenes ENABLE ROW LEVEL SECURITY;

--
-- Name: consentimientos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.consentimientos ENABLE ROW LEVEL SECURITY;

--
-- Name: consultas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.consultas ENABLE ROW LEVEL SECURITY;

--
-- Name: consultorios; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.consultorios ENABLE ROW LEVEL SECURITY;

--
-- Name: cotizacion_pagos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.cotizacion_pagos ENABLE ROW LEVEL SECURITY;

--
-- Name: cotizacion_partidas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.cotizacion_partidas ENABLE ROW LEVEL SECURITY;

--
-- Name: cotizaciones; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.cotizaciones ENABLE ROW LEVEL SECURITY;

--
-- Name: dgis_lotes_exportacion; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.dgis_lotes_exportacion ENABLE ROW LEVEL SECURITY;

--
-- Name: documentos_intercambio; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.documentos_intercambio ENABLE ROW LEVEL SECURITY;

--
-- Name: ece_audit_logs; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.ece_audit_logs ENABLE ROW LEVEL SECURITY;

--
-- Name: edge_devices; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.edge_devices ENABLE ROW LEVEL SECURITY;

--
-- Name: edge_documents; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.edge_documents ENABLE ROW LEVEL SECURITY;

--
-- Name: encuentros_clinicos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.encuentros_clinicos ENABLE ROW LEVEL SECURITY;

--
-- Name: enfermeros; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.enfermeros ENABLE ROW LEVEL SECURITY;

--
-- Name: enmiendas_clinicas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.enmiendas_clinicas ENABLE ROW LEVEL SECURITY;

--
-- Name: espacio_tipos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.espacio_tipos ENABLE ROW LEVEL SECURITY;

--
-- Name: especialidad_guia_dgis; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.especialidad_guia_dgis ENABLE ROW LEVEL SECURITY;

--
-- Name: especialidades_medicas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.especialidades_medicas ENABLE ROW LEVEL SECURITY;

--
-- Name: evaluaciones_especializadas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.evaluaciones_especializadas ENABLE ROW LEVEL SECURITY;

--
-- Name: farmacia_almacen_tipos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.farmacia_almacen_tipos ENABLE ROW LEVEL SECURITY;

--
-- Name: farmacia_almacenes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.farmacia_almacenes ENABLE ROW LEVEL SECURITY;

--
-- Name: farmacia_movimientos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.farmacia_movimientos ENABLE ROW LEVEL SECURITY;

--
-- Name: farmacia_solicitud_partidas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.farmacia_solicitud_partidas ENABLE ROW LEVEL SECURITY;

--
-- Name: farmacia_solicitudes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.farmacia_solicitudes ENABLE ROW LEVEL SECURITY;

--
-- Name: firmas_avanzadas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.firmas_avanzadas ENABLE ROW LEVEL SECURITY;

--
-- Name: hospital_cuidados; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.hospital_cuidados ENABLE ROW LEVEL SECURITY;

--
-- Name: interconsultas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.interconsultas ENABLE ROW LEVEL SECURITY;

--
-- Name: lab_convenios; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.lab_convenios ENABLE ROW LEVEL SECURITY;

--
-- Name: lab_estudios; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.lab_estudios ENABLE ROW LEVEL SECURITY;

--
-- Name: lab_muestras; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.lab_muestras ENABLE ROW LEVEL SECURITY;

--
-- Name: lab_orden_partidas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.lab_orden_partidas ENABLE ROW LEVEL SECURITY;

--
-- Name: lab_ordenes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.lab_ordenes ENABLE ROW LEVEL SECURITY;

--
-- Name: lab_proveedores; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.lab_proveedores ENABLE ROW LEVEL SECURITY;

--
-- Name: lab_resultados; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.lab_resultados ENABLE ROW LEVEL SECURITY;

--
-- Name: liquidaciones_honorarios; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.liquidaciones_honorarios ENABLE ROW LEVEL SECURITY;

--
-- Name: lotes_medicamentos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.lotes_medicamentos ENABLE ROW LEVEL SECURITY;

--
-- Name: medicamento_categorias; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.medicamento_categorias ENABLE ROW LEVEL SECURITY;

--
-- Name: medicamentos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.medicamentos ENABLE ROW LEVEL SECURITY;

--
-- Name: medicos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.medicos ENABLE ROW LEVEL SECURITY;

--
-- Name: message_consents; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.message_consents ENABLE ROW LEVEL SECURITY;

--
-- Name: notas_clinicas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.notas_clinicas ENABLE ROW LEVEL SECURITY;

--
-- Name: pacientes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.pacientes ENABLE ROW LEVEL SECURITY;

--
-- Name: paquete_partidas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.paquete_partidas ENABLE ROW LEVEL SECURITY;

--
-- Name: paquetes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.paquetes ENABLE ROW LEVEL SECURITY;

--
-- Name: payment_orders; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.payment_orders ENABLE ROW LEVEL SECURITY;

--
-- Name: perfil_documento_tipos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.perfil_documento_tipos ENABLE ROW LEVEL SECURITY;

--
-- Name: perfil_documentos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.perfil_documentos ENABLE ROW LEVEL SECURITY;

--
-- Name: perfiles_profesionales; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.perfiles_profesionales ENABLE ROW LEVEL SECURITY;

--
-- Name: perfiles_solicitud; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.perfiles_solicitud ENABLE ROW LEVEL SECURITY;

--
-- Name: pos_devolucion_partidas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.pos_devolucion_partidas ENABLE ROW LEVEL SECURITY;

--
-- Name: pos_devoluciones; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.pos_devoluciones ENABLE ROW LEVEL SECURITY;

--
-- Name: pos_turnos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.pos_turnos ENABLE ROW LEVEL SECURITY;

--
-- Name: pos_venta_partidas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.pos_venta_partidas ENABLE ROW LEVEL SECURITY;

--
-- Name: pos_ventas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.pos_ventas ENABLE ROW LEVEL SECURITY;

--
-- Name: print_agents; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.print_agents ENABLE ROW LEVEL SECURITY;

--
-- Name: receta_cierres; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.receta_cierres ENABLE ROW LEVEL SECURITY;

--
-- Name: receta_entregas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.receta_entregas ENABLE ROW LEVEL SECURITY;

--
-- Name: receta_solicitudes; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.receta_solicitudes ENABLE ROW LEVEL SECURITY;

--
-- Name: recetas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.recetas ENABLE ROW LEVEL SECURITY;

--
-- Name: recurso_asignaciones; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.recurso_asignaciones ENABLE ROW LEVEL SECURITY;

--
-- Name: revisiones_juridicas; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.revisiones_juridicas ENABLE ROW LEVEL SECURITY;

--
-- Name: agenda_asistentes salud_agenda_asistentes_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_agenda_asistentes_tenant_isolation ON salud.agenda_asistentes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: agenda_citas salud_agenda_citas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_agenda_citas_tenant_isolation ON salud.agenda_citas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: agenda_disponibilidades salud_agenda_disponibilidades_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_agenda_disponibilidades_tenant_isolation ON salud.agenda_disponibilidades USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: checador_correcciones salud_checador_correcciones_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_checador_correcciones_tenant_isolation ON salud.checador_correcciones USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: checador_dispositivos salud_checador_dispositivos_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_checador_dispositivos_tenant_isolation ON salud.checador_dispositivos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: checador_horas_extra salud_checador_horas_extra_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_checador_horas_extra_tenant_isolation ON salud.checador_horas_extra USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: checador_marcajes salud_checador_marcajes_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_checador_marcajes_tenant_isolation ON salud.checador_marcajes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: citas salud_citas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_citas_tenant_isolation ON salud.citas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: cobros salud_cobros_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_cobros_tenant_isolation ON salud.cobros USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: comisiones_bancarias salud_comisiones_bancarias_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_comisiones_bancarias_tenant_isolation ON salud.comisiones_bancarias USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: compras_orden_items salud_compras_orden_items_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_compras_orden_items_tenant_isolation ON salud.compras_orden_items USING ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint));


--
-- Name: compras_ordenes salud_compras_ordenes_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_compras_ordenes_tenant_isolation ON salud.compras_ordenes USING ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint));


--
-- Name: compras_proveedores salud_compras_proveedores_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_compras_proveedores_tenant_isolation ON salud.compras_proveedores USING ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint));


--
-- Name: compras_usuario_almacenes salud_compras_usuario_almacenes_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_compras_usuario_almacenes_tenant_isolation ON salud.compras_usuario_almacenes USING ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint));


--
-- Name: consentimientos salud_consentimientos_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_consentimientos_tenant_isolation ON salud.consentimientos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: consultas salud_consultas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_consultas_tenant_isolation ON salud.consultas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: consultorios salud_consultorios_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_consultorios_tenant_isolation ON salud.consultorios USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: dgis_lotes_exportacion salud_dgis_lotes_exportacion_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_dgis_lotes_exportacion_tenant_isolation ON salud.dgis_lotes_exportacion USING ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint));


--
-- Name: ece_audit_logs salud_ece_audit_logs_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_ece_audit_logs_tenant_isolation ON salud.ece_audit_logs USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: encuentros_clinicos salud_encuentros_clinicos_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_encuentros_clinicos_tenant_isolation ON salud.encuentros_clinicos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: enfermeros salud_enfermeros_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_enfermeros_tenant_isolation ON salud.enfermeros USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: enmiendas_clinicas salud_enmiendas_clinicas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_enmiendas_clinicas_tenant_isolation ON salud.enmiendas_clinicas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: evaluaciones_especializadas salud_evaluaciones_especializadas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_evaluaciones_especializadas_tenant_isolation ON salud.evaluaciones_especializadas USING ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint));


--
-- Name: farmacia_almacenes salud_farmacia_almacenes_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_farmacia_almacenes_tenant_isolation ON salud.farmacia_almacenes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: farmacia_movimientos salud_farmacia_movimientos_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_farmacia_movimientos_tenant_isolation ON salud.farmacia_movimientos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: farmacia_solicitud_partidas salud_farmacia_solicitud_partidas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_farmacia_solicitud_partidas_tenant_isolation ON salud.farmacia_solicitud_partidas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: farmacia_solicitudes salud_farmacia_solicitudes_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_farmacia_solicitudes_tenant_isolation ON salud.farmacia_solicitudes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: interconsultas salud_interconsultas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_interconsultas_tenant_isolation ON salud.interconsultas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: liquidaciones_honorarios salud_liquidaciones_honorarios_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_liquidaciones_honorarios_tenant_isolation ON salud.liquidaciones_honorarios USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: lotes_medicamentos salud_lotes_medicamentos_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_lotes_medicamentos_tenant_isolation ON salud.lotes_medicamentos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: medicamentos salud_medicamentos_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_medicamentos_tenant_isolation ON salud.medicamentos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: medicos salud_medicos_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_medicos_tenant_isolation ON salud.medicos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: notas_clinicas salud_notas_clinicas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_notas_clinicas_tenant_isolation ON salud.notas_clinicas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: pacientes salud_pacientes_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_pacientes_tenant_isolation ON salud.pacientes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: perfiles_profesionales salud_perfiles_profesionales_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_perfiles_profesionales_tenant_isolation ON salud.perfiles_profesionales USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: recetas salud_recetas_tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY salud_recetas_tenant_isolation ON salud.recetas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: sellos_tiempo_clinicos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.sellos_tiempo_clinicos ENABLE ROW LEVEL SECURITY;

--
-- Name: servicio_insumos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.servicio_insumos ENABLE ROW LEVEL SECURITY;

--
-- Name: servicio_precios; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.servicio_precios ENABLE ROW LEVEL SECURITY;

--
-- Name: servicio_tipos; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.servicio_tipos ENABLE ROW LEVEL SECURITY;

--
-- Name: servicios; Type: ROW SECURITY; Schema: salud; Owner: -
--

ALTER TABLE salud.servicios ENABLE ROW LEVEL SECURITY;

--
-- Name: espacio_tipos tenant_catalog_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON salud.espacio_tipos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: especialidad_guia_dgis tenant_catalog_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON salud.especialidad_guia_dgis USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: especialidades_medicas tenant_catalog_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON salud.especialidades_medicas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: farmacia_almacen_tipos tenant_catalog_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON salud.farmacia_almacen_tipos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: medicamento_categorias tenant_catalog_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON salud.medicamento_categorias USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: perfil_documento_tipos tenant_catalog_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON salud.perfil_documento_tipos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: servicio_tipos tenant_catalog_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_catalog_isolation ON salud.servicio_tipos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (tenant_id IS NULL) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: autorizaciones tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.autorizaciones USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: certificados_profesionales tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.certificados_profesionales USING ((((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) AND (user_id = (NULLIF(current_setting('app.current_user_id'::text, true), ''::text))::bigint)) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK ((((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) AND (user_id = (NULLIF(current_setting('app.current_user_id'::text, true), ''::text))::bigint)) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: clinic_connections tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.clinic_connections USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: clinic_messages tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.clinic_messages USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: clinic_print_jobs tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.clinic_print_jobs USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: clinic_printers tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.clinic_printers USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: clinical_archives tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.clinical_archives USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: cotizacion_pagos tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.cotizacion_pagos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: cotizacion_partidas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.cotizacion_partidas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: cotizaciones tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.cotizaciones USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: documentos_intercambio tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.documentos_intercambio USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: edge_devices tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.edge_devices USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: edge_documents tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.edge_documents USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: firmas_avanzadas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.firmas_avanzadas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: hospital_cuidados tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.hospital_cuidados USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: lab_convenios tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.lab_convenios USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: lab_estudios tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.lab_estudios USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: lab_muestras tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.lab_muestras USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: lab_orden_partidas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.lab_orden_partidas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: lab_ordenes tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.lab_ordenes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: lab_proveedores tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.lab_proveedores USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: lab_resultados tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.lab_resultados USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: message_consents tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.message_consents USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: paquete_partidas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.paquete_partidas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: paquetes tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.paquetes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: payment_orders tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.payment_orders USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: perfil_documentos tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.perfil_documentos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: perfiles_solicitud tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.perfiles_solicitud USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: pos_devolucion_partidas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.pos_devolucion_partidas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: pos_devoluciones tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.pos_devoluciones USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: pos_turnos tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.pos_turnos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: pos_venta_partidas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.pos_venta_partidas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: pos_ventas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.pos_ventas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: print_agents tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.print_agents USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: receta_cierres tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.receta_cierres USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: receta_entregas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.receta_entregas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: receta_solicitudes tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.receta_solicitudes USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: recurso_asignaciones tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.recurso_asignaciones USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: revisiones_juridicas tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.revisiones_juridicas USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: sellos_tiempo_clinicos tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.sellos_tiempo_clinicos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: servicio_insumos tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.servicio_insumos USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: servicio_precios tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.servicio_precios USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: servicios tenant_isolation; Type: POLICY; Schema: salud; Owner: -
--

CREATE POLICY tenant_isolation ON salud.servicios USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: access_exceptions; Type: ROW SECURITY; Schema: security; Owner: -
--

ALTER TABLE security.access_exceptions ENABLE ROW LEVEL SECURITY;

--
-- Name: break_glass_accesses; Type: ROW SECURITY; Schema: security; Owner: -
--

ALTER TABLE security.break_glass_accesses ENABLE ROW LEVEL SECURITY;

--
-- Name: data_access_log; Type: ROW SECURITY; Schema: security; Owner: -
--

ALTER TABLE security.data_access_log ENABLE ROW LEVEL SECURITY;

--
-- Name: data_exports; Type: ROW SECURITY; Schema: security; Owner: -
--

ALTER TABLE security.data_exports ENABLE ROW LEVEL SECURITY;

--
-- Name: query_policies; Type: ROW SECURITY; Schema: security; Owner: -
--

ALTER TABLE security.query_policies ENABLE ROW LEVEL SECURITY;

--
-- Name: registered_devices; Type: ROW SECURITY; Schema: security; Owner: -
--

ALTER TABLE security.registered_devices ENABLE ROW LEVEL SECURITY;

--
-- Name: tenant_access_policies; Type: ROW SECURITY; Schema: security; Owner: -
--

ALTER TABLE security.tenant_access_policies ENABLE ROW LEVEL SECURITY;

--
-- Name: access_exceptions tenant_isolation_access_exceptions; Type: POLICY; Schema: security; Owner: -
--

CREATE POLICY tenant_isolation_access_exceptions ON security.access_exceptions USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: tenant_access_policies tenant_isolation_access_policies; Type: POLICY; Schema: security; Owner: -
--

CREATE POLICY tenant_isolation_access_policies ON security.tenant_access_policies USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: break_glass_accesses tenant_isolation_break_glass; Type: POLICY; Schema: security; Owner: -
--

CREATE POLICY tenant_isolation_break_glass ON security.break_glass_accesses USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: data_access_log tenant_isolation_data_access_log; Type: POLICY; Schema: security; Owner: -
--

CREATE POLICY tenant_isolation_data_access_log ON security.data_access_log USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: data_exports tenant_isolation_data_exports; Type: POLICY; Schema: security; Owner: -
--

CREATE POLICY tenant_isolation_data_exports ON security.data_exports USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: query_policies tenant_isolation_query_policies; Type: POLICY; Schema: security; Owner: -
--

CREATE POLICY tenant_isolation_query_policies ON security.query_policies USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: registered_devices tenant_isolation_registered_devices; Type: POLICY; Schema: security; Owner: -
--

CREATE POLICY tenant_isolation_registered_devices ON security.registered_devices USING (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text))) WITH CHECK (((tenant_id = (NULLIF(current_setting('app.current_tenant_id'::text, true), ''::text))::bigint) OR (current_setting('app.tenant_bypass'::text, true) = 'on'::text)));


--
-- Name: omnia_ledger_triggers_stay_enabled; Type: EVENT TRIGGER; Schema: -; Owner: -
--

CREATE EVENT TRIGGER omnia_ledger_triggers_stay_enabled ON ddl_command_end
         WHEN TAG IN ('ALTER TABLE')
   EXECUTE FUNCTION public.omnia_guard_ledger_trigger_state();


--
-- Name: omnia_ledger_triggers_stay_present; Type: EVENT TRIGGER; Schema: -; Owner: -
--

CREATE EVENT TRIGGER omnia_ledger_triggers_stay_present ON sql_drop
         WHEN TAG IN ('DROP TRIGGER')
   EXECUTE FUNCTION public.omnia_guard_ledger_trigger_drop();


--
-- PostgreSQL database dump complete
--

\unrestrict 9bfQ9oh6nw6FZoatLPAaLe5sN0sUwJYPKoGL091v31sV5L6g3xQjIQCrOG5vwO6

