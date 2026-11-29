FROM golang:1.27 AS build

WORKDIR /src

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod go mod download

# rely on .dockerignore to avoid copy anything you don't want
COPY . .

# Use a builder cache to speed up local development
# CGO is disabled as we do not rely on calling any C code
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 \
	go build -o /app ./cmd/ingest/

# minimal base image with non root user
# this image does not container a shell nor a package manager
# will need to build a health check into the app maybe
FROM gcr.io/distroless/static:nonroot
COPY --from=build /app /usr/local/bin/pwdr
CMD ["/usr/local/bin/pwdr"]
