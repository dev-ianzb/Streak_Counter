CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    price NUMERIC(10,2) NOT NULL,
    quantity INT NOT NULL DEFAULT 0
);


CREATE TABLE public.streakactivity (
	id serial4 NOT NULL,
	name text NOT NULL,
	streak_count int NOT NULL,
    previous_date date NOT NULL,
);

