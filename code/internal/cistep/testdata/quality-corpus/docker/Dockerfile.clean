FROM docker.io/library/node:20.12.2-bookworm-slim
WORKDIR /app
ENV NODE_ENV=production
COPY package.json package-lock.json ./
RUN npm ci --omit=dev --ignore-scripts
COPY app.js index.js lib.js ./
COPY fixtures ./fixtures
USER node
EXPOSE 3000
CMD ["node", "index.js"]
