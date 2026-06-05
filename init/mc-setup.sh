#!/bin/sh
set -e

echo "Waiting for MinIO to be ready..."
until mc alias set local http://minio:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" 2>/dev/null; do
  sleep 2
done
echo "MinIO ready."

mc mb --ignore-existing local/uploads
mc mb --ignore-existing local/thumbs
mc mb --ignore-existing local/pdf-pages

echo "Buckets created."

mc event remove local/uploads arn:minio:sqs::PRIMARY:amqp --event put,delete 2>/dev/null || true
mc event add local/uploads arn:minio:sqs::PRIMARY:amqp --event put,delete
echo "Bucket notifications configured."
mc event list local/uploads
