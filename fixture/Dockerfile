FROM scratch
COPY service /service
USER 65532:65532
ENTRYPOINT ["/service"]
HEALTHCHECK --interval=30s --timeout=2s --retries=3 CMD ["/service", "probe"]
