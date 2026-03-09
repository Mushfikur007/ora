use serde::{Deserialize, Serialize};
use uuid::Uuid;
use chrono::{DateTime, Utc};

/// Multi-company context passed through every request.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CompanyContext {
    pub company_id: Uuid,
    pub company_code: String,
    pub currency_code: String,
    pub timezone: String,
}

/// Lightweight user identity carried by the request token.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UserContext {
    pub user_id: Uuid,
    pub company_id: Uuid,
    pub role_id: Option<Uuid>,
    pub email: String,
    pub locale: String,
}

/// Represents a single invoice line before persistence.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct InvoiceLineInput {
    pub description: String,
    pub quantity: f64,
    pub unit_price: f64,
    pub tax_rate: f64,    // 0.20 = 20%
    pub discount_pct: f64,
}

/// Represents a product in-memory.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Product {
    pub id: Uuid,
    pub sku: String,
    pub name: String,
    pub unit_of_measure: String,
    pub sale_price: f64,
    pub cost_price: f64,
    pub reorder_point: f64,
    pub reorder_qty: f64,
}

/// A stock level snapshot for a single warehouse–product pair.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StockLevel {
    pub warehouse_id: Uuid,
    pub product_id: Uuid,
    pub quantity_on_hand: f64,
    pub quantity_reserved: f64,
    pub updated_at: DateTime<Utc>,
}

impl StockLevel {
    pub fn available(&self) -> f64 {
        (self.quantity_on_hand - self.quantity_reserved).max(0.0)
    }

    pub fn needs_reorder(&self, reorder_point: f64) -> bool {
        self.available() <= reorder_point
    }
}
