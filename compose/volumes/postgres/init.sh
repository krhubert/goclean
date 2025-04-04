#!/bin/sh

# re-export compose password as pg_restore known environment variable
export PGPASSWORD="${POSTGRES_PASSWORD}"

dump_file="/docker-entrypoint-initdb.d/${POSTGRES_DB}.pgdump"

# only restore if dump file exists.
# this check prevents any errors on the first run
# when the dump file is not present
if [ -f "${dump_file}" ]; then
  pg_restore -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" "${dump_file}"
fi
