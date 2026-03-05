# ─── ORA AI Service Dockerfile ────────────────────────────────
FROM python:3.11-slim AS base

WORKDIR /app

# System deps (for scikit-learn / scipy)
RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc g++ curl && \
    rm -rf /var/lib/apt/lists/*

# Install Python deps
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy source
COPY ai/ ./ai/

EXPOSE 8001
CMD ["uvicorn", "ai.services.main:app", "--host", "0.0.0.0", "--port", "8001"]
