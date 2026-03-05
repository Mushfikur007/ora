/*!
Inventory domain logic – pure functions.
*/
use crate::errors::OraError;

/// Economic Order Quantity (EOQ) – Wilson formula.
///
///  EOQ = sqrt( 2 * D * S / H )
///  D = annual demand units, S = ordering cost, H = holding cost per unit/year
pub fn economic_order_quantity(
    annual_demand: f64,
    ordering_cost: f64,
    holding_cost_per_unit: f64,
) -> Result<f64, OraError> {
    if annual_demand <= 0.0 {
        return Err(OraError::Validation("Annual demand must be > 0".into()));
    }
    if ordering_cost <= 0.0 {
        return Err(OraError::Validation("Ordering cost must be > 0".into()));
    }
    if holding_cost_per_unit <= 0.0 {
        return Err(OraError::Validation("Holding cost must be > 0".into()));
    }
    Ok((2.0 * annual_demand * ordering_cost / holding_cost_per_unit).sqrt())
}

/// Reorder point = average daily demand × lead time + safety stock.
pub fn reorder_point(
    avg_daily_demand: f64,
    lead_time_days: f64,
    safety_stock: f64,
) -> f64 {
    (avg_daily_demand * lead_time_days + safety_stock).max(0.0)
}

/// Days of Supply = quantity_on_hand / avg_daily_demand.
pub fn days_of_supply(quantity_on_hand: f64, avg_daily_demand: f64) -> f64 {
    if avg_daily_demand <= 0.0 {
        return f64::INFINITY;
    }
    quantity_on_hand / avg_daily_demand
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn eoq_basic() {
        // Classic textbook example: D=1000, S=10, H=2.5  →  EOQ ≈ 89.44
        let eoq = economic_order_quantity(1000.0, 10.0, 2.5).unwrap();
        assert!((eoq - 89.44).abs() < 0.1, "eoq={eoq}");
    }

    #[test]
    fn reorder_point_basic() {
        let rop = reorder_point(20.0, 5.0, 50.0);
        assert_eq!(rop, 150.0);
    }

    #[test]
    fn days_of_supply_zero_demand() {
        assert_eq!(days_of_supply(100.0, 0.0), f64::INFINITY);
    }
}
