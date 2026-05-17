FROM debian:12-slim

WORKDIR /app

ENV ENV=prod \
    PORT=9000 \
    FC_FUNC_CODE_PATH=/app

COPY code/ /app/

RUN chmod +x /app/server

EXPOSE 9000

CMD ["/app/server"]
