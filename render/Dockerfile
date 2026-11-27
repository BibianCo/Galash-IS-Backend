FROM golang:1.26-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download && go build -o auth .

FROM postgres:16-alpine
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /app/auth .
COPY database/init.sql /app/init.sql
COPY database/migrations/ /app/migrations/
COPY database/seed/synthetic.sql /app/synthetic.sql
COPY render/entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh
EXPOSE 8080
ENTRYPOINT ["/app/entrypoint.sh"]
