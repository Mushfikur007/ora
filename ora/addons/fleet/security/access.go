// Package security defines access rules for the fleet module.
package security

import "ora-erp/kernel"

// Register adds all fleet access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"fleet_vehicle_brands",
		"fleet_vehicle_models",
		"fleet_vehicle_states",
		"fleet_vehicles",
		"fleet_vehicle_odometer",
		"fleet_service_types",
		"fleet_vehicle_log_services",
		"fleet_vehicle_log_contracts",
	}

	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID: "access_" + table + "_admin", Name: table + " admin access",
				Model: table, Module: "fleet", Group: "admin",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_manager", Name: table + " manager access",
				Model: table, Module: "fleet", Group: "manager",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_user", Name: table + " user access",
				Model: table, Module: "fleet", Group: "user",
				PermRead: true, PermWrite: false, PermCreate: false, PermUnlink: false,
			},
		)
	}
}
