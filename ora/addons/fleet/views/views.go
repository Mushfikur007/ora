// Package views defines UI view definitions for the fleet module.
package views

import "ora-erp/kernel"

// Register adds all fleet view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Vehicles ────────────────────────────────────────
		kernel.ViewDef{
			ID: "fleet_vehicles_list", Name: "Vehicles List", Model: "fleet_vehicles",
			Module: "fleet", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Vehicle", Type: "char", Sortable: true, Searchable: true},
				{Name: "license_plate", Label: "License Plate", Type: "char", Sortable: true, Searchable: true},
				{Name: "model_id", Label: "Model", Type: "char", Sortable: true},
				{Name: "driver_id", Label: "Driver", Type: "char", Sortable: true},
				{Name: "state_id", Label: "Status", Type: "char", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "fleet_vehicles_form", Name: "Vehicle Form", Model: "fleet_vehicles",
			Module: "fleet", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Vehicle", Type: "char", Required: true},
				{Name: "license_plate", Label: "License Plate", Type: "char"},
				{Name: "vin_sn", Label: "VIN", Type: "char"},
				{Name: "model_id", Label: "Model", Type: "char"},
				{Name: "brand_id", Label: "Brand", Type: "char"},
				{Name: "driver_id", Label: "Driver", Type: "char"},
				{Name: "state_id", Label: "Status", Type: "char"},
				{Name: "fuel_type", Label: "Fuel Type", Type: "selection"},
				{Name: "transmission", Label: "Transmission", Type: "selection"},
				{Name: "odometer", Label: "Last Odometer", Type: "decimal", Readonly: true},
				{Name: "car_value", Label: "Catalog Value", Type: "decimal"},
				{Name: "acquisition_date", Label: "Acquisition Date", Type: "date"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Vehicle Models ──────────────────────────────────
		kernel.ViewDef{
			ID: "fleet_vehicle_models_list", Name: "Vehicle Models List", Model: "fleet_vehicle_models",
			Module: "fleet", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Model", Type: "char", Sortable: true, Searchable: true},
				{Name: "brand_id", Label: "Brand", Type: "char", Sortable: true},
				{Name: "vehicle_type", Label: "Type", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "fleet_vehicle_models_form", Name: "Vehicle Model Form", Model: "fleet_vehicle_models",
			Module: "fleet", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Model", Type: "char", Required: true},
				{Name: "brand_id", Label: "Brand", Type: "char", Required: true},
				{Name: "vehicle_type", Label: "Type", Type: "selection"},
				{Name: "transmission", Label: "Transmission", Type: "selection"},
				{Name: "fuel_type", Label: "Fuel Type", Type: "selection"},
				{Name: "horsepower", Label: "Horsepower", Type: "integer"},
				{Name: "co2", Label: "CO2 Emissions", Type: "decimal"},
			}},
		},

		// ── Service Logs ────────────────────────────────────
		kernel.ViewDef{
			ID: "fleet_vehicle_log_services_list", Name: "Service Logs List", Model: "fleet_vehicle_log_services",
			Module: "fleet", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "vehicle_id", Label: "Vehicle", Type: "char", Sortable: true, Searchable: true},
				{Name: "service_type_id", Label: "Service Type", Type: "char", Sortable: true},
				{Name: "date", Label: "Date", Type: "date", Sortable: true},
				{Name: "amount", Label: "Amount", Type: "decimal", Sortable: true},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "fleet_vehicle_log_services_form", Name: "Service Log Form", Model: "fleet_vehicle_log_services",
			Module: "fleet", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "vehicle_id", Label: "Vehicle", Type: "char", Required: true},
				{Name: "service_type_id", Label: "Service Type", Type: "char"},
				{Name: "date", Label: "Date", Type: "date"},
				{Name: "amount", Label: "Amount", Type: "decimal", Required: true},
				{Name: "state", Label: "Status", Type: "selection"},
				{Name: "description", Label: "Description", Type: "text"},
				{Name: "notes", Label: "Notes", Type: "text"},
			}},
		},

		// ── Contracts ───────────────────────────────────────
		kernel.ViewDef{
			ID: "fleet_vehicle_log_contracts_list", Name: "Contracts List", Model: "fleet_vehicle_log_contracts",
			Module: "fleet", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "vehicle_id", Label: "Vehicle", Type: "char", Sortable: true, Searchable: true},
				{Name: "cost_subtype_id", Label: "Type", Type: "char", Sortable: true},
				{Name: "start_date", Label: "Start Date", Type: "date", Sortable: true},
				{Name: "expiration_date", Label: "Expiration Date", Type: "date", Sortable: true},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "fleet_vehicle_log_contracts_form", Name: "Contract Form", Model: "fleet_vehicle_log_contracts",
			Module: "fleet", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "vehicle_id", Label: "Vehicle", Type: "char", Required: true},
				{Name: "name", Label: "Name", Type: "char"},
				{Name: "cost_subtype_id", Label: "Type", Type: "char"},
				{Name: "start_date", Label: "Start Date", Type: "date"},
				{Name: "expiration_date", Label: "Expiration Date", Type: "date"},
				{Name: "cost_generated", Label: "Recurring Cost", Type: "decimal"},
				{Name: "cost_frequency", Label: "Frequency", Type: "selection"},
				{Name: "state", Label: "Status", Type: "selection"},
			}},
		},
	)
}
