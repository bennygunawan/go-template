FROM golang:latest AS build-stage

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
ADD . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app

FROM gcr.io/distroless/base-debian11 AS build-release-stage
WORKDIR /
COPY --from=build-stage /app /app
EXPOSE 8080

USER nonroot:nonroot
ENTRYPOINT ["/app"]
CMD ["rest"]

#docker build -t violedgrace/golang-rest .
#docker run violedgrace/golang-rest