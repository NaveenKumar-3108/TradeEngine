CREATE TABLE public.currency_pairs (
	id serial4 NOT NULL,
	base_currency text NOT NULL,
	quote_currency text NOT NULL,
	created_at timestamp DEFAULT now() NULL,
	CONSTRAINT currency_pairs_base_currency_quote_currency_key UNIQUE (base_currency, quote_currency),
	CONSTRAINT currency_pairs_pkey PRIMARY KEY (id)
);


CREATE TABLE public.orders (
	id serial4 NOT NULL,
	user_id int4 NULL,
	pair text NULL,
	side text NULL,
	price numeric NULL,
	quantity numeric NULL,
	filled_quantity numeric DEFAULT 0 NULL,
	status text NULL,
	created_at timestamp DEFAULT now() NULL,
	CONSTRAINT orders_pkey PRIMARY KEY (id),
	CONSTRAINT orders_side_check CHECK ((side = ANY (ARRAY['buy'::text, 'sell'::text]))),
	CONSTRAINT orders_status_check CHECK ((status = ANY (ARRAY['open'::text, 'filled'::text, 'partial'::text, 'cancelled'::text])))
);


INSERT INTO currency_pairs (base_currency, quote_currency)
VALUES ('BTC', 'USDT')
ON CONFLICT (base_currency, quote_currency) DO NOTHING;
