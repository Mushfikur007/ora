/*!
Finance domain logic – pure functions, no I/O.
All monetary values are f64 for performance;
use rust_decimal for exact accounting in production.
*/
use crate::types::InvoiceLineInput;
use crate::errors::OraError;

/// Compute a single invoice line total.
///  line_total = (quantity × unit_price × (1 - discount_pct)) × (1 + tax_rate)
pub fn compute_line_total(line: &InvoiceLineInput) -> Result<f64, OraError> {
    if line.quantity < 0.0 {
        return Err(OraError::Validation("Quantity must be >= 0".into()));
    }
    if line.unit_price < 0.0 {
        return Err(OraError::Validation("Unit price must be >= 0".into()));
    }
    if !(0.0..=1.0).contains(&line.discount_pct) {
        return Err(OraError::Validation("Discount must be between 0 and 1".into()));
    }
    if !(0.0..=1.0).contains(&line.tax_rate) {
        return Err(OraError::Validation("Tax rate must be between 0 and 1".into()));
    }

    let subtotal  = line.quantity * line.unit_price * (1.0 - line.discount_pct);
    let tax       = subtotal * line.tax_rate;
    Ok(((subtotal + tax) * 100.0).round() / 100.0)
}

/// Aggregate invoice totals from a slice of line inputs.
pub struct InvoiceTotals {
    pub subtotal:     f64,
    pub tax_amount:   f64,
    pub total_amount: f64,
}

pub fn compute_invoice_totals(lines: &[InvoiceLineInput]) -> Result<InvoiceTotals, OraError> {
    if lines.is_empty() {
        return Err(OraError::Validation("Invoice must have at least one line".into()));
    }

    let mut subtotal   = 0.0_f64;
    let mut tax_amount = 0.0_f64;

    for line in lines {
        let net = line.quantity * line.unit_price * (1.0 - line.discount_pct);
        subtotal   += net;
        tax_amount += net * line.tax_rate;
    }

    Ok(InvoiceTotals {
        subtotal:     (subtotal   * 100.0).round() / 100.0,
        tax_amount:   (tax_amount * 100.0).round() / 100.0,
        total_amount: ((subtotal + tax_amount) * 100.0).round() / 100.0,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sample_line(qty: f64, price: f64, tax: f64, disc: f64) -> InvoiceLineInput {
        InvoiceLineInput {
            description: "Test item".into(),
            quantity: qty,
            unit_price: price,
            tax_rate: tax,
            discount_pct: disc,
        }
    }

    #[test]
    fn line_total_no_discount_no_tax() {
        let line = sample_line(2.0, 100.0, 0.0, 0.0);
        assert_eq!(compute_line_total(&line).unwrap(), 200.0);
    }

    #[test]
    fn line_total_with_tax() {
        let line = sample_line(1.0, 100.0, 0.20, 0.0);
        // subtotal=100, tax=20 → 120
        let total = compute_line_total(&line).unwrap();
        assert!((total - 120.0).abs() < 0.01);
    }

    #[test]
    fn invoice_totals_two_lines() {
        let lines = vec![
            sample_line(2.0, 50.0, 0.10, 0.0),  // 100 + 10 tax = 110
            sample_line(1.0, 200.0, 0.20, 0.0), // 200 + 40 tax = 240
        ];
        let totals = compute_invoice_totals(&lines).unwrap();
        assert_eq!(totals.subtotal, 300.0);
        assert_eq!(totals.tax_amount, 50.0);
        assert_eq!(totals.total_amount, 350.0);
    }

    #[test]
    fn negative_quantity_is_error() {
        let line = sample_line(-1.0, 100.0, 0.0, 0.0);
        assert!(compute_line_total(&line).is_err());
    }
}
