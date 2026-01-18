Create Table if not exists products(
  id BIGSERIAL Primary key,
  name text not null,
  price_in_centers INTEGER NOT NULL Check(price_in_centers >=0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);


-- DROP Table if exists products;