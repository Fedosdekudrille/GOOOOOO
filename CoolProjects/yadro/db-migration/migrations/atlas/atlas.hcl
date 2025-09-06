table "goose_db_version" {
  schema = schema.public
  column "id" {
    null = false
    type = serial
  }
  column "version_id" {
    null = false
    type = bigint
  }
  column "is_applied" {
    null = false
    type = boolean
  }
  column "tstamp" {
    null    = true
    type    = timestamp
    default = sql("now()")
  }
  primary_key {
    columns = [column.id]
  }
}
table "users" {
  schema = schema.public
  column "id" {
    null = false
    type = serial
  }
  column "username" {
    null = false
    type = character_varying(255)
  }
  column "email" {
    null = false
    type = character_varying(255)
  }
  column "age"{
    null = true
    type = integer
  }
  primary_key {
    columns = [column.id]
  }
  unique "users_email_key" {
    columns = [column.email]
  }
}
schema "public" {
  comment = "standard public schema"
}
