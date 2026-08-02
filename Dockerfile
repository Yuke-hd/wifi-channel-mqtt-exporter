FROM python:3.13-alpine3.23

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

RUN apk add --no-cache iw \
    && test -x /usr/sbin/iw

WORKDIR /app

COPY requirements.txt ./
RUN pip install --no-cache-dir --no-compile -r requirements.txt

COPY --chmod=0444 wifi_channel_exporter.py ./

CMD ["python", "wifi_channel_exporter.py"]
