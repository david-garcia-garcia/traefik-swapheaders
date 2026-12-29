FROM python:3.15-slim

WORKDIR /app

# Create a simple HTTP server that sets response headers
COPY server.py examples.py /app/

CMD ["python", "server.py"]
