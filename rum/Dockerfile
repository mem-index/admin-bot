FROM postgres:17

# Install build dependencies
RUN apt-get update && apt-get install -y git build-essential postgresql-server-dev-17

# Clone and build RUM extension
RUN git clone https://github.com/postgrespro/rum.git /tmp/rum && \
    cd /tmp/rum && \
    make USE_PGXS=1 && \
    make USE_PGXS=1 install && \
    rm -rf /tmp/rum

RUN apt-get purge -y --auto-remove git build-essential

# Optionally, add an init script to create the extension in the database
COPY init-rum.sql /docker-entrypoint-initdb.d/
