# Cross-border E-commerce ERP | 跨境电商ERP系统

[English](#english) | [中文](#中文)

## English

Multi-platform e-commerce ERP for cross-border sellers. Aggregates orders from Amazon, Shopify, Shopee with smart inventory allocation, procurement, profit calculation, logistics tracking and financial reports.

### Features
- **Multi-platform Sync**: Amazon/Shopify/Shopee order aggregation via scheduled tasks
- **Inventory**: Multi-warehouse stock, smart allocation, low-stock alerts
- **Procurement**: Purchase orders, supplier management, cost tracking
- **Profit**: Multi-currency settlement, fee deduction, per-order P&L
- **Logistics**: Tracking integration, shipping label generation
- **Reports**: Sales analytics, inventory turnover, profit dashboard (EasyExcel export)

### Tech Stack
Go 1.22 + Gin + PostgreSQL + Redis + XXL-JOB (scheduling) + NATS

### Quick Start
```bash
git clone https://github.com/CodingFervor/crossborder-ecommerce-erp.git
cd crossborder-ecommerce-erp && docker-compose up -d && go run cmd/api/main.go
```

## 中文

面向跨境卖家的多平台电商ERP，聚合亚马逊/Shopify/Shopee订单，智能库存调拨、采购管理、多币种利润核算。

### 快速开始
```bash
git clone https://github.com/CodingFervor/crossborder-ecommerce-erp.git
cd crossborder-ecommerce-erp && docker-compose up -d && go run cmd/api/main.go
```

## License: MIT
