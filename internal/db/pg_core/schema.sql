\restrict dbmate

-- Dumped from database version 18.6 (Homebrew)
-- Dumped by pg_dump version 18.6 (Homebrew)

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

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: chapters; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.chapters (
    id bigint NOT NULL,
    uuid uuid DEFAULT uuidv7() NOT NULL,
    user_id bigint NOT NULL,
    creator_id bigint NOT NULL,
    writing_id bigint NOT NULL,
    title text NOT NULL,
    chapter_number integer NOT NULL,
    published boolean DEFAULT false NOT NULL,
    published_before boolean DEFAULT false NOT NULL,
    content_db smallint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: chapters_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.chapters ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.chapters_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: creators; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.creators (
    id bigint NOT NULL,
    uuid uuid DEFAULT uuidv7() NOT NULL,
    user_id bigint NOT NULL,
    creator_language regconfig DEFAULT 'english'::regconfig NOT NULL,
    name text NOT NULL,
    creator_handle text NOT NULL,
    creator_name_search_vector tsvector GENERATED ALWAYS AS ((to_tsvector(creator_language, name) || to_tsvector(creator_language, creator_handle))) STORED,
    about text DEFAULT ''::text NOT NULL,
    topics text[] DEFAULT ARRAY[]::text[] NOT NULL,
    tags text[] DEFAULT ARRAY[]::text[] NOT NULL,
    writing_types text[] DEFAULT ARRAY[]::text[] NOT NULL,
    rank bigint DEFAULT 0 NOT NULL,
    rel_rank bigint DEFAULT 0 NOT NULL,
    donations bigint DEFAULT 0 NOT NULL,
    supporters bigint DEFAULT 0 NOT NULL,
    followers bigint DEFAULT 0 NOT NULL,
    subscribers bigint DEFAULT 0 NOT NULL,
    views bigint DEFAULT 0 NOT NULL,
    flags bigint DEFAULT 0 NOT NULL,
    rank_tracker bigint DEFAULT 0 NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    last_published timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT creators_creator_handle_check CHECK ((length(creator_handle) < 100)),
    CONSTRAINT creators_name_check CHECK ((length(name) < 100)),
    CONSTRAINT creators_tags_check CHECK ((cardinality(tags) <= 20))
);


--
-- Name: creators_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.creators ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.creators_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version character varying NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id bigint NOT NULL,
    uuid uuid DEFAULT uuidv7() NOT NULL,
    email text NOT NULL,
    username text DEFAULT ''::text NOT NULL,
    user_handle text DEFAULT ''::text NOT NULL,
    reading_history boolean DEFAULT false NOT NULL,
    is_adult boolean DEFAULT false NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT users_email_check CHECK ((length(email) < 255)),
    CONSTRAINT users_user_handle_check CHECK ((length(user_handle) < 100)),
    CONSTRAINT users_username_check CHECK ((length(username) < 100))
);


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.users ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: writings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.writings (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    creator_id bigint NOT NULL,
    uuid uuid DEFAULT uuidv7() NOT NULL,
    writing_language regconfig DEFAULT 'english'::regconfig NOT NULL,
    title text NOT NULL,
    subtitle text DEFAULT ''::text NOT NULL,
    title_search_vector tsvector GENERATED ALWAYS AS ((to_tsvector(writing_language, title) || to_tsvector(writing_language, subtitle))) STORED,
    description text DEFAULT ''::text NOT NULL,
    writing_type text NOT NULL,
    topics text[] DEFAULT ARRAY[]::text[] NOT NULL,
    tags text[] DEFAULT ARRAY[]::text[] NOT NULL,
    rank bigint DEFAULT 0 NOT NULL,
    rel_rank bigint DEFAULT 0 NOT NULL,
    views bigint DEFAULT 0 NOT NULL,
    list_adds bigint DEFAULT 0 NOT NULL,
    likes bigint DEFAULT 0 NOT NULL,
    lib_adds bigint DEFAULT 0 NOT NULL,
    donations bigint DEFAULT 0 NOT NULL,
    flags bigint DEFAULT 0 NOT NULL,
    rank_tracker bigint DEFAULT 0 NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    published boolean DEFAULT false NOT NULL,
    published_before boolean DEFAULT false NOT NULL,
    last_published timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    is_adult boolean DEFAULT true,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT writings_description_check CHECK ((length(description) < 300)),
    CONSTRAINT writings_subtitle_check CHECK ((length(subtitle) < 100)),
    CONSTRAINT writings_tags_check CHECK ((cardinality(tags) <= 20)),
    CONSTRAINT writings_title_check CHECK ((length(title) < 100)),
    CONSTRAINT writings_topics_check CHECK ((cardinality(topics) <= 3))
);


--
-- Name: writings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.writings ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.writings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: chapters chapters_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chapters
    ADD CONSTRAINT chapters_pkey PRIMARY KEY (id);


--
-- Name: creators creators_creator_handle_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.creators
    ADD CONSTRAINT creators_creator_handle_key UNIQUE (creator_handle);


--
-- Name: creators creators_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.creators
    ADD CONSTRAINT creators_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: users unique_user_handle; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT unique_user_handle UNIQUE (user_handle);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: writings writings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.writings
    ADD CONSTRAINT writings_pkey PRIMARY KEY (id);


--
-- Name: idx_chapters_uuid; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chapters_uuid ON public.chapters USING btree (uuid);


--
-- Name: idx_chapters_writing_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_chapters_writing_id ON public.chapters USING btree (writing_id);


--
-- Name: idx_creator_tags; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creator_tags ON public.creators USING gin (tags);


--
-- Name: idx_creator_topics; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creator_topics ON public.creators USING gin (topics);


--
-- Name: idx_creator_writing_types; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creator_writing_types ON public.creators USING gin (writing_types);


--
-- Name: idx_creators_last_published; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creators_last_published ON public.creators USING btree (last_published);


--
-- Name: idx_creators_name_search; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creators_name_search ON public.creators USING gin (creator_name_search_vector);


--
-- Name: idx_creators_rank; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creators_rank ON public.creators USING btree (rank);


--
-- Name: idx_creators_rel_rank; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creators_rel_rank ON public.creators USING btree (rel_rank);


--
-- Name: idx_creators_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creators_user_id ON public.creators USING btree (user_id);


--
-- Name: idx_creators_uuid; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_creators_uuid ON public.creators USING btree (uuid);


--
-- Name: idx_users_uuid; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_uuid ON public.users USING btree (uuid);


--
-- Name: idx_writings_creator_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_creator_id ON public.writings USING btree (creator_id);


--
-- Name: idx_writings_last_published; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_last_published ON public.writings USING btree (last_published);


--
-- Name: idx_writings_rank; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_rank ON public.writings USING btree (rank);


--
-- Name: idx_writings_rel_rank; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_rel_rank ON public.writings USING btree (rel_rank);


--
-- Name: idx_writings_tags; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_tags ON public.writings USING gin (tags);


--
-- Name: idx_writings_title_search; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_title_search ON public.writings USING gin (title_search_vector);


--
-- Name: idx_writings_topics; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_topics ON public.writings USING gin (topics);


--
-- Name: idx_writings_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_user_id ON public.writings USING btree (user_id);


--
-- Name: idx_writings_uuid; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_writings_uuid ON public.writings USING btree (uuid);


--
-- Name: chapters chapters_creator_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chapters
    ADD CONSTRAINT chapters_creator_id_fkey FOREIGN KEY (creator_id) REFERENCES public.creators(id) ON DELETE CASCADE;


--
-- Name: chapters chapters_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chapters
    ADD CONSTRAINT chapters_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: chapters chapters_writing_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.chapters
    ADD CONSTRAINT chapters_writing_id_fkey FOREIGN KEY (writing_id) REFERENCES public.writings(id) ON DELETE CASCADE;


--
-- Name: creators creators_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.creators
    ADD CONSTRAINT creators_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: writings writings_creator_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.writings
    ADD CONSTRAINT writings_creator_id_fkey FOREIGN KEY (creator_id) REFERENCES public.creators(id) ON DELETE CASCADE;


--
-- Name: writings writings_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.writings
    ADD CONSTRAINT writings_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict dbmate


--
-- Dbmate schema migrations
--

INSERT INTO public.schema_migrations (version) VALUES
    ('20260623031619'),
    ('20260624164610'),
    ('20260813232323'),
    ('20260917171937'),
    ('20260917172407'),
    ('20260917172519'),
    ('20260917172626'),
    ('20260917172721'),
    ('20260917172923'),
    ('20260917172957'),
    ('20260917234555'),
    ('20260927195007'),
    ('20261002191400'),
    ('20261013211553'),
    ('20261223064847'),
    ('20261223135220');
