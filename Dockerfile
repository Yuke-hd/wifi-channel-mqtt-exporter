FROM python:3.13-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

RUN apt-get update \
    && apt-get install --no-install-recommends -y iw \
    && rm -rf /var/lib/apt/lists/* \
    && test -x /usr/sbin/iw

WORKDIR /app

COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

COPY wifi_channel_exporter.py ./

RUN chmod 0444 /app/wifi_channel_exporter.py

CMD ["python", "wifi_channel_exporter.py"]
