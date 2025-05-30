FROM golang:1.22-alpine AS builder

ARG GITLAB_USERNAME
ARG GITLAB_TOKEN

WORKDIR /app
RUN apk add --no-cache git

RUN printf "machine gitlab.com\n  login %s\n  password %s\n" \
        "${GITLAB_USERNAME}" "${GITLAB_TOKEN}" \
    > /root/.netrc \
&& chmod 600 /root/.netrc

ENV GOPRIVATE=gitlab.com/whodo-projects/saas/*
ENV GOPROXY=direct
ENV GONOSUMDB=gitlab.com/whodo-projects/saas/*

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o whodo-api-tracking ./cmd/app

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/whodo-api-tracking .

EXPOSE 8045

CMD ["./whodo-api-tracking"]