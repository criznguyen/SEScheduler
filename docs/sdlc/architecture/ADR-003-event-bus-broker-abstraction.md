# ADR-003: Event Bus — Broker Abstraction (Kafka / RabbitMQ)

## Status
Accepted

## Scope
Backend, platform/infra

## Context
Event Bus cần Publish/Subscribe giữa các service. PO yêu cầu **implement cả Kafka và RabbitMQ**, chuyển đổi qua **env key**.

## Decision
- **Implement cả hai**: **Kafka** và **RabbitMQ** đều phải có implementation (không chỉ một hoặc “mở rộng sau”). Abstraction: interface Publish(topic, payload), Subscribe(topic, handler).
- **Switch bằng env key**: Chọn broker tại runtime qua **env key** `BROKER_TYPE`: `kafka` → Kafka (env `BROKER_KAFKA_ADDR`), `rabbitmq` → RabbitMQ (env `BROKER_RABBIT_URL`), không set hoặc giá trị khác → NoopBus.
- **API thống nhất**: REST hoặc SDK gọi Publish/Subscribe không phụ thuộc broker bên dưới; mapping topic → Kafka topic hoặc RabbitMQ exchange + routing key theo convention.
- **SME**: Có thể chạy 1 broker instance (single node). **Enterprise**: Broker cluster, mirroring/replication theo best practice (E-HA-4).

## Consequences
- **Positive**: Đổi broker qua config; tích hợp được với hạ tầng hiện có (Kafka hoặc RabbitMQ).
- **Negative**: Cần maintain hai implementation; semantic (ordering, retention) có thể khác nhau giữa Kafka và RabbitMQ — document rõ.
