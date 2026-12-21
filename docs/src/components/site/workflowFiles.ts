// Paths here match the local side of each component's source.files mapping.
const tag = `#!/bin/sh
set -eu
printf 'tag=%s\\n' "\${CI_COMMIT_SHA:?Set the build SHA}" >> "$ORK_OUTPUT_ENV"`;

const service = (name: string, image: string, port: string) => `services:
  ${name}:
    image: registry.example.com/${image}:\${IMAGE_TAG}
    ports:
      - "${port}"`;

const ready = `#!/bin/sh
set -eu
url="http://127.0.0.1:$PORT"
curl -fsS --retry 12 --retry-connrefused --retry-delay 1 \\
  "$url/health" -o /dev/null`;

const database = `services:
  db:
    image: postgres:16
    environment:
      POSTGRES_USER: ork
      POSTGRES_DB: sandbox
      POSTGRES_PASSWORD: \${PGPASSWORD:?Set PGPASSWORD}
    ports:
      - "127.0.0.1::5432"`;

const postgres = `#!/bin/sh
set -eu
export PGHOST=127.0.0.1 PGUSER=ork PGDATABASE=sandbox
export PGPORT="\${PGPORT:?Missing published port}"
for attempt in $(seq 1 30); do
  pg_isready -q && break
  sleep 1
done`;

export const workflowFiles = {
  preview: {
    'checkout.yml': service('web', 'checkout', '80'),
    'tag.sh': tag,
    'check.sh': `${ready}
curl -fsS "$url/checkout" -o /dev/null`,
  },
  demo: {
    'demo.yml': `services:
  desk:
    image: registry.example.com/helpdesk:demo
    ports:
      - "80"
    volumes:
      - tickets:/data

volumes:
  tickets: {}`,
    'seed.sh': `${ready}
for subject in "Reset password" "Update billing address"; do
  curl -fsS "$url/tickets" --data-urlencode "subject=$subject"
done`,
  },
  agents: {
    'db.yml': database,
    'seed.sh': `${postgres}
psql -X -v ON_ERROR_STOP=1 <<'SQL'
CREATE TABLE tasks (id int PRIMARY KEY, title text);
INSERT INTO tasks VALUES (1, 'Review patch'), (2, 'Run suite');
SQL`,
  },
  tests: {
    'api.yml': service('api', 'api', '127.0.0.1::80'),
    'tag.sh': tag,
    'test.sh': `${ready}
curl -fsS "$url/products" | jq -e 'type == "array"' > report.txt
echo "report=$PWD/report.txt" >> "$ORK_OUTPUT_ENV"`,
  },
  migrations: {
    'db.yml': database,
    'migrate.sh': `${postgres}
psql -X -v ON_ERROR_STOP=1 <<'SQL'
CREATE TABLE customers (id int PRIMARY KEY, name text, email text);
INSERT INTO customers VALUES (1, 'Sam', NULL), (2, 'Sam', 'sam@example.com');
SQL
count=$(psql -XAtc 'SELECT count(*) FROM customers')
echo "rows_before=$count" >> "$ORK_OUTPUT_ENV"

time psql -X -v ON_ERROR_STOP=1 <<'SQL'
BEGIN;
CREATE TABLE contacts (id int PRIMARY KEY REFERENCES customers, email text);
INSERT INTO contacts SELECT id, email FROM customers;
ALTER TABLE customers DROP COLUMN email;
COMMIT;
SQL`,
    'verify.sh': `${postgres}
rows=$(psql -XAtc 'SELECT count(*) FROM customers JOIN contacts USING (id)')
echo "Expected $EXPECTED customers, found $rows"
test "$rows" -eq "$EXPECTED"`,
  },
};
