# ---- build stage ----
FROM golang:1.22 AS build
WORKDIR /src

# Copy go.mod first so dependency downloads are cached across builds.
# (go mod download works from go.mod alone and writes go.sum in-container.)
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /app/server .

# ---- runtime stage ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
