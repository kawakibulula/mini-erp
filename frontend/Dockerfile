FROM oven/bun:1.4.3
USER root
WORKDIR /app
COPY --chown=bun:bun package.json bun.lock ./
RUN chown bun:bun /app
USER bun
RUN bun install --frozen-lockfile
COPY --chown=bun:bun . .
EXPOSE 5173
CMD ["bun", "--bun", "run", "dev", "--host", "0.0.0.0", "--strictPort"]
