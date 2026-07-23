FROM gcr.io/distroless/static-debian12:nonroot@sha256:f5b485ea962d9bd1186b2f6b3a061191539b905b82ec395de78cbfae51f20e35 AS runtime

WORKDIR /app
COPY dist/apimind-server /app/apimind-server
COPY etc/apimind.docker.yaml /app/etc/apimind.yaml

USER nonroot:nonroot
EXPOSE 8888
ENTRYPOINT ["/app/apimind-server"]
CMD ["-f", "/app/etc/apimind.yaml"]
