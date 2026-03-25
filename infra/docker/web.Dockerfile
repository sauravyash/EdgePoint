FROM node:20-alpine
WORKDIR /app
COPY apps/web/package.json ./
RUN npm install
COPY apps/web .
EXPOSE 3000
ENV NEXT_TELEMETRY_DISABLED=1
CMD ["sh", "-c", "npm run dev -- --hostname 0.0.0.0 --port 3000"]
