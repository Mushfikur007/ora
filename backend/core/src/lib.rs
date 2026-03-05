/*!
ORA ERP – Core Engine (Rust)
============================================================
Performance-critical business logic:
  - Domain types (Company, User, Invoice ...)
  - Validation rules
  - Financial calculations (line totals, tax, totals)
  - Inventory math (EOQ, available quantity)
  - Audit trail building
*/

pub mod types;
pub mod finance;
pub mod inventory;
pub mod errors;

pub fn healthcheck() -> &'static str {
    "ok"
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn healthcheck_returns_ok() {
        assert_eq!(healthcheck(), "ok");
    }
}

