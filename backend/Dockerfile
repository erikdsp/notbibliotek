FROM golang:1.26 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY backend/ ./backend/
COPY docs/ ./docs/

RUN CGO_ENABLED=0 go build -o /out/notbibliotek-api ./backend/cmd/api
RUN CGO_ENABLED=0 go build -o /out/hashpassword ./backend/cmd/hashpassword


FROM debian:trixie-slim AS runtime

WORKDIR /app

COPY --from=build /out/notbibliotek-api ./notbibliotek-api
COPY --from=build /out/hashpassword ./hashpassword

USER 10001:10001

EXPOSE 8080

ENTRYPOINT ["/app/notbibliotek-api"]