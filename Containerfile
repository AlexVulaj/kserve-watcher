FROM gcr.io/distroless/static-debian12:nonroot
COPY kserve-watcher /kserve-watcher
ENTRYPOINT ["/kserve-watcher"]
