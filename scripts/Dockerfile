FROM alpine:3.20

RUN apk add --no-cache bash coreutils curl

WORKDIR /app
COPY scripts/seed.sh ./seed.sh

ENTRYPOINT ["/bin/bash", "/app/seed.sh"]
