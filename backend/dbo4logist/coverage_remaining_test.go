package dbo4logist

import (
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/strongo/strongoapp/with"
)

func TestShippingPointStatus_Empty(t *testing.T) {
	assert.Error(t, validateShippingPointStatus("status", ""))
}

func TestOrderCounterpartyRoles_Empty(t *testing.T) {
	assert.Error(t, ValidateOrderCounterpartyRoles("role", ""))
}

func TestShippingPointBase_Validate_Branches(t *testing.T) {
	t.Run("notes_with_spaces", func(t *testing.T) {
		sp := ShippingPointBase{
			Status: ShippingPointStatusPending,
			FreightPoint: FreightPoint{
				Tasks: []ShippingPointTask{ShippingPointTaskPick},
			},
			Notes: " notes ",
		}
		assert.Error(t, sp.Validate())
	})

	t.Run("freight_point_error", func(t *testing.T) {
		sp := ShippingPointBase{
			Status: ShippingPointStatusPending,
			FreightPoint: FreightPoint{
				ToLoad: &FreightLoad{NumberOfPallets: -1},
			},
		}
		assert.Error(t, sp.Validate())
	})
}

func TestFreightPoint_ToUnload_Invalid(t *testing.T) {
	fp := FreightPoint{
		ToUnload: &FreightLoad{NumberOfPallets: -1},
	}
	assert.Error(t, fp.Validate())
}

func TestLogistSpaceDbo_Validate_Branches(t *testing.T) {
	t.Run("invalid_user_ids", func(t *testing.T) {
		s := LogistSpaceDbo{
			WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{""}},
			Roles:       []string{string(CompanyRoleBuyer)},
		}
		assert.Error(t, s.Validate())
	})

	t.Run("untrimmed_order_number_prefix", func(t *testing.T) {
		s := LogistSpaceDbo{
			WithUserIDs:       dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
			Roles:             []string{string(CompanyRoleBuyer)},
			OrderNumberPrefix: " PRE ",
		}
		assert.Error(t, s.Validate())
	})
}

func TestOrderBase_Validate_Branches(t *testing.T) {
	t.Run("counterparties_error", func(t *testing.T) {
		ob := OrderBase{
			Status:    OrderStatusDraft,
			Direction: OrderDirectionImport,
			WithCounterparties: WithCounterparties{
				Counterparties: []*OrderCounterparty{{ContactID: ""}},
			},
		}
		assert.Error(t, ob.Validate())
	})

	t.Run("flags_error", func(t *testing.T) {
		ob := OrderBase{
			Status:    OrderStatusDraft,
			Direction: OrderDirectionImport,
			FlagsField: with.FlagsField{
				Flags: []string{" "},
			},
		}
		assert.Error(t, ob.Validate())
	})

	t.Run("validateCounterparty_nil", func(t *testing.T) {
		ob := OrderBase{}
		assert.NoError(t, ob.validateCounterparty(nil, nil))
	})

	t.Run("validateCounterparty_invalid_cp", func(t *testing.T) {
		ob := OrderBase{}
		assert.Error(t, ob.validateCounterparty(&OrderCounterparty{}, nil))
	})

	t.Run("validateCounterparty_duplicate", func(t *testing.T) {
		ob := OrderBase{}
		cp := &OrderCounterparty{ContactID: "c1", Role: CounterpartyRoleBuyer, Title: "Buyer", CountryID: "US"}
		assert.Error(t, ob.validateCounterparty(cp, []string{"c1:buyer"}))
	})
}

func TestWithCounterparties_Validate_Branches(t *testing.T) {
	t.Run("invalid_child", func(t *testing.T) {
		wc := WithCounterparties{Counterparties: []*OrderCounterparty{{ContactID: ""}}}
		assert.Error(t, wc.Validate())
	})

	t.Run("duplicate_role_and_id", func(t *testing.T) {
		wc := WithCounterparties{
			Counterparties: []*OrderCounterparty{
				{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "B1"},
				{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "B1"},
			},
		}
		assert.Error(t, wc.Validate())
	})
}

func TestWithOrderContacts_Validate_Duplicate(t *testing.T) {
	woc := WithOrderContacts{
		Contacts: []*OrderContact{
			{ID: "c1", Title: "C1", Type: briefs4contactus.ContactTypeCompany, CountryID: "US"},
			{ID: "c1", Title: "C1", Type: briefs4contactus.ContactTypeCompany, CountryID: "US"},
		},
	}
	assert.Error(t, woc.Validate())
}

func TestOrderContainerBase_Validate_FlagsAndTags(t *testing.T) {
	b1 := OrderContainerBase{
		Type:       ContainerType20ft,
		FlagsField: with.FlagsField{Flags: []string{" "}},
	}
	assert.Error(t, b1.Validate())

	b2 := OrderContainerBase{
		Type:      ContainerType20ft,
		TagsField: with.TagsField{Tags: []string{" "}},
	}
	assert.Error(t, b2.Validate())
}

func TestWithOrderContainers_RemoveContainer_NotFound(t *testing.T) {
	v := WithOrderContainers{Containers: []*OrderContainer{{ID: "c1"}}}
	containers, found := v.RemoveContainer("c2")
	assert.False(t, found)
	assert.Len(t, containers, 1)
}

func TestWithOrderContainers_GenerateRandomContainerID_Panic(t *testing.T) {
	chars := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	var containers []*OrderContainer
	for i := 0; i < len(chars); i++ {
		for j := 0; j < len(chars); j++ {
			containers = append(containers, &OrderContainer{ID: string([]byte{chars[i], chars[j]})})
		}
	}
	v := WithOrderContainers{Containers: containers}
	assert.Panics(t, func() {
		v.GenerateRandomContainerID()
	})
}

func TestWithShippingPoints_NewOrderShippingPointID_Panic(t *testing.T) {
	chars := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	var points []*OrderShippingPoint
	for i := 0; i < len(chars); i++ {
		for j := 0; j < len(chars); j++ {
			points = append(points, &OrderShippingPoint{ID: string([]byte{chars[i], chars[j]})})
		}
	}
	v := WithShippingPoints{ShippingPoints: points}
	assert.Panics(t, func() {
		v.NewOrderShippingPointID()
	})
}

func TestContainerPoint_Validate_EndpointsError(t *testing.T) {
	cp := ContainerPoint{
		ShippingPointID: "SP1",
		ContainerID:     "C1",
		ShippingPointBase: ShippingPointBase{
			Status: ShippingPointStatusPending,
			FreightPoint: FreightPoint{
				Tasks: []ShippingPointTask{ShippingPointTaskPick},
			},
		},
		ContainerEndpoints: ContainerEndpoints{
			Arrival: &ContainerEndpoint{ByContactID: " bad "},
		},
	}
	assert.Error(t, cp.Validate())
}

func TestWithContainerPoints_DatesOverlap_And_Remove(t *testing.T) {
	t.Run("remove_all_matches", func(t *testing.T) {
		v := WithContainerPoints{ContainerPoints: []*ContainerPoint{{ContainerID: "C1"}}}
		removed := v.removeContainerPoints(func(p *ContainerPoint) bool { return true })
		assert.Empty(t, removed)
		assert.Empty(t, v.ContainerPoints)
	})

	t.Run("scheduled_dates_overlap_arrival", func(t *testing.T) {
		order := *buildValidOrder()
		order.ShippingPoints = append(order.ShippingPoints,
			&OrderShippingPoint{
				ID: "SP2",
				ShippingPointBase: ShippingPointBase{
					Status:       ShippingPointStatusPending,
					FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
				},
				Counterparty: ShippingPointCounterparty{ContactID: "port1", Title: "Port From"},
			})
		p1 := &ContainerPoint{
			ContainerID:     "C1",
			ShippingPointID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			ContainerEndpoints: ContainerEndpoints{
				Arrival:   &ContainerEndpoint{ScheduledDate: "2026-01-05"},
				Departure: &ContainerEndpoint{ScheduledDate: "2026-01-20"},
			},
		}
		p2 := &ContainerPoint{
			ContainerID:     "C1",
			ShippingPointID: "SP2",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			ContainerEndpoints: ContainerEndpoints{
				Arrival:   &ContainerEndpoint{ScheduledDate: "2026-01-01"},
				Departure: &ContainerEndpoint{ScheduledDate: "2026-01-10"},
			},
		}
		v := WithContainerPoints{ContainerPoints: []*ContainerPoint{p1, p2}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("actual_dates_overlap_arrival", func(t *testing.T) {
		order := *buildValidOrder()
		order.ShippingPoints = append(order.ShippingPoints,
			&OrderShippingPoint{
				ID: "SP2",
				ShippingPointBase: ShippingPointBase{
					Status:       ShippingPointStatusPending,
					FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
				},
				Counterparty: ShippingPointCounterparty{ContactID: "port1", Title: "Port From"},
			})
		p1 := &ContainerPoint{
			ContainerID:     "C1",
			ShippingPointID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			ContainerEndpoints: ContainerEndpoints{
				Arrival:   &ContainerEndpoint{ActualDate: "2026-01-01"},
				Departure: &ContainerEndpoint{ActualDate: "2026-01-10"},
			},
		}
		p2 := &ContainerPoint{
			ContainerID:     "C1",
			ShippingPointID: "SP2",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			ContainerEndpoints: ContainerEndpoints{
				Arrival:   &ContainerEndpoint{ActualDate: "2026-01-05"},
				Departure: &ContainerEndpoint{ActualDate: "2026-01-15"},
			},
		}
		v := WithContainerPoints{ContainerPoints: []*ContainerPoint{p1, p2}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("actual_dates_overlap_departure", func(t *testing.T) {
		order := *buildValidOrder()
		order.ShippingPoints = append(order.ShippingPoints,
			&OrderShippingPoint{
				ID: "SP2",
				ShippingPointBase: ShippingPointBase{
					Status:       ShippingPointStatusPending,
					FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
				},
				Counterparty: ShippingPointCounterparty{ContactID: "port1", Title: "Port From"},
			})
		p1 := &ContainerPoint{
			ContainerID:     "C1",
			ShippingPointID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			ContainerEndpoints: ContainerEndpoints{
				Arrival:   &ContainerEndpoint{ActualDate: "2026-01-01"},
				Departure: &ContainerEndpoint{ActualDate: "2026-01-10"},
			},
		}
		p2 := &ContainerPoint{
			ContainerID:     "C1",
			ShippingPointID: "SP2",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			ContainerEndpoints: ContainerEndpoints{
				Arrival:   &ContainerEndpoint{ActualDate: "2025-12-01"},
				Departure: &ContainerEndpoint{ActualDate: "2026-01-05"},
			},
		}
		v := WithContainerPoints{ContainerPoints: []*ContainerPoint{p1, p2}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("departure_trucker_not_found", func(t *testing.T) {
		order := *buildValidOrder()
		p := &ContainerPoint{
			ContainerID:     "C1",
			ShippingPointID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			ContainerEndpoints: ContainerEndpoints{
				Departure: &ContainerEndpoint{ByContactID: "ghost-trucker"},
			},
		}
		v := WithContainerPoints{ContainerPoints: []*ContainerPoint{p}}
		assert.Error(t, v.validateOrder(order))
	})
}

func TestSegmentsFilter_Validate_Branches(t *testing.T) {
	sf1 := SegmentsFilter{FromShippingPointID: " bad "}
	assert.Error(t, sf1.Validate())

	sf2 := SegmentsFilter{FromShippingPointID: "sp1", ToShippingPointID: " bad "}
	assert.Error(t, sf2.Validate())
}

func TestContainerSegmentKey_Validate_ToError(t *testing.T) {
	k := ContainerSegmentKey{
		ContainerID: "C1",
		From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "c1", Role: CounterpartyRolePickPoint}, ShippingPointID: "SP1"},
		To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{Role: "bad"}},
	}
	assert.Error(t, k.Validate())
}

func TestWithSegments_GetSegmentByKey_MatchKey(t *testing.T) {
	s := &ContainerSegment{
		ContainerSegmentKey: ContainerSegmentKey{
			ContainerID: "C1",
			From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "c1", Role: CounterpartyRoleBuyer}},
			To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "c2", Role: CounterpartyRoleReceiver}},
		},
	}
	v := WithSegments{Segments: []*ContainerSegment{s}}
	key := ContainerSegmentKey{
		ContainerID: "C1",
		From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "c1", Role: CounterpartyRoleBuyer}},
		To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "c2", Role: CounterpartyRoleReceiver}},
	}
	assert.Equal(t, s, v.GetSegmentByKey(key))
}

func TestValidateOrderSegment_Branches(t *testing.T) {
	order := *buildValidOrder()

	t.Run("to_endpoint_error", func(t *testing.T) {
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}},
				To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "ghost", Role: CounterpartyRolePortTo}},
			},
		}
		assert.Error(t, validateOrderSegment(order, seg))
	})

	t.Run("bad_byContactID", func(t *testing.T) {
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}},
				To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}},
			},
			ByContactID: " bad ",
		}
		assert.Error(t, validateOrderSegment(order, seg))
	})

	t.Run("missing_shippingPointID_for_non_port", func(t *testing.T) {
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "buyer1", Role: CounterpartyRoleBuyer}},
				To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}},
			},
		}
		assert.Error(t, validateOrderSegment(order, seg))
	})

	t.Run("shippingPointID_not_found", func(t *testing.T) {
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From: SegmentEndpoint{
					SegmentCounterparty: SegmentCounterparty{ContactID: "buyer1", Role: CounterpartyRoleBuyer},
					ShippingPointID:     "ghost-sp",
				},
				To: SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}},
			},
		}
		assert.Error(t, validateOrderSegment(order, seg))
	})

	t.Run("container_point_missing", func(t *testing.T) {
		orderCopy := order
		orderCopy.ContainerPoints = nil
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From: SegmentEndpoint{
					SegmentCounterparty: SegmentCounterparty{ContactID: "buyer1", Role: CounterpartyRoleBuyer},
					ShippingPointID:     "SP1",
				},
				To: SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}},
			},
		}
		assert.Error(t, validateOrderSegment(orderCopy, seg))
	})

	t.Run("dates_nil_but_point_has_date", func(t *testing.T) {
		orderCopy := order
		orderCopy.ContainerPoints[0].Departure = &ContainerEndpoint{ScheduledDate: "2026-01-01"}
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From: SegmentEndpoint{
					SegmentCounterparty: SegmentCounterparty{ContactID: "buyer1", Role: CounterpartyRoleBuyer},
					ShippingPointID:     "SP1",
				},
				To: SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}},
			},
		}
		assert.Error(t, validateOrderSegment(orderCopy, seg))
	})

	t.Run("arrival_date_mismatch", func(t *testing.T) {
		orderCopy := order
		orderCopy.ContainerPoints[0].Arrival = &ContainerEndpoint{ScheduledDate: "2026-01-01"}
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}},
				To: SegmentEndpoint{
					SegmentCounterparty: SegmentCounterparty{ContactID: "buyer1", Role: CounterpartyRoleBuyer},
					ShippingPointID:     "SP1",
				},
			},
			Dates: &SegmentDates{Arrives: "2026-02-02"},
		}
		assert.Error(t, validateOrderSegment(orderCopy, seg))
	})

	t.Run("unknown_field_panics", func(t *testing.T) {
		seg := &ContainerSegment{ContainerSegmentKey: ContainerSegmentKey{ContainerID: "C1"}}
		endpoint := SegmentEndpoint{
			SegmentCounterparty: SegmentCounterparty{ContactID: "buyer1", Role: CounterpartyRoleBuyer},
			ShippingPointID:     "SP1",
		}
		assert.Panics(t, func() {
			_ = validateSegmentEndpoint(order, seg, "other", endpoint)
		})
	})
}

func TestShippingPointLocation_Validate_AddressError(t *testing.T) {
	loc := ShippingPointLocation{
		ContactID: "c1",
		Title:     "Title",
		Address:   &dbmodels.Address{CountryID: "TOOLONG"},
	}
	assert.Error(t, loc.Validate())
}

func TestOrderShippingPoint_Validate_Branches(t *testing.T) {
	t.Run("tasks_error", func(t *testing.T) {
		sp := OrderShippingPoint{
			ID: "sp1",
			ShippingPointBase: ShippingPointBase{
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{"bogus"}},
			},
		}
		assert.Error(t, sp.Validate())
	})

	t.Run("status_error", func(t *testing.T) {
		sp := OrderShippingPoint{
			ID: "sp1",
			ShippingPointBase: ShippingPointBase{
				Status:       "bogus",
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
		}
		assert.Error(t, sp.Validate())
	})

	t.Run("counterparty_error", func(t *testing.T) {
		sp := OrderShippingPoint{
			ID: "sp1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			Counterparty: ShippingPointCounterparty{ContactID: ""},
		}
		assert.Error(t, sp.Validate())
	})

	t.Run("location_error", func(t *testing.T) {
		sp := OrderShippingPoint{
			ID: "sp1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			Counterparty: ShippingPointCounterparty{ContactID: "c1", Title: "T"},
			Location:     &ShippingPointLocation{ContactID: ""},
		}
		assert.Error(t, sp.Validate())
	})
}

func TestWithShippingPoints_Validate_DuplicateLocation(t *testing.T) {
	sp1 := &OrderShippingPoint{
		ID: "SP1",
		ShippingPointBase: ShippingPointBase{
			Status:       ShippingPointStatusPending,
			FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
		},
		Counterparty: ShippingPointCounterparty{ContactID: "c1", Title: "T1"},
		Location:     &ShippingPointLocation{ContactID: "loc1", Title: "L1", Address: &dbmodels.Address{CountryID: "US"}},
	}
	sp2 := &OrderShippingPoint{
		ID: "SP2",
		ShippingPointBase: ShippingPointBase{
			Status:       ShippingPointStatusPending,
			FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
		},
		Counterparty: ShippingPointCounterparty{ContactID: "c2", Title: "T2"},
		Location:     &ShippingPointLocation{ContactID: "loc1", Title: "L1", Address: &dbmodels.Address{CountryID: "US"}},
	}
	wsp := WithShippingPoints{ShippingPoints: []*OrderShippingPoint{sp1, sp2}}
	assert.Error(t, wsp.Validate())
}

func TestWithShippingPoints_validateShippingPoint_Branches(t *testing.T) {
	order := *buildValidOrder()
	wsp := &WithShippingPoints{}

	t.Run("task_load_dispatch_point", func(t *testing.T) {
		sp := &OrderShippingPoint{
			ID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskLoad}},
			},
			Counterparty: ShippingPointCounterparty{ContactID: "buyer1", Title: "Buyer"},
			Location:     &ShippingPointLocation{ContactID: "loc1", Title: "Pick Location", Address: &dbmodels.Address{CountryID: "US"}},
		}
		// Counterparty for load is DispatchPoint
		orderCopy := order
		orderCopy.Counterparties[2].Role = CounterpartyRoleDispatchPoint
		assert.NoError(t, wsp.validateShippingPoint(0, sp, orderCopy))
	})

	t.Run("task_unload_receive_point", func(t *testing.T) {
		sp := &OrderShippingPoint{
			ID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskUnload}},
			},
			Counterparty: ShippingPointCounterparty{ContactID: "buyer1", Title: "Buyer"},
			Location:     &ShippingPointLocation{ContactID: "loc1", Title: "Pick Location", Address: &dbmodels.Address{CountryID: "US"}},
		}
		// Counterparty for unload is ReceivePoint
		orderCopy := order
		orderCopy.Counterparties[2].Role = CounterpartyRoleReceivePoint
		assert.NoError(t, wsp.validateShippingPoint(0, sp, orderCopy))
	})

	t.Run("location_nil_for_location_counterparty_type", func(t *testing.T) {
		sp := &OrderShippingPoint{
			ID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskLoad}},
			},
			Counterparty: ShippingPointCounterparty{ContactID: "buyer1", Title: "Buyer"},
			Location:     nil, // causes contactID == "" and continue
		}
		assert.NoError(t, wsp.validateShippingPoint(0, sp, order))
	})

	t.Run("contact_not_found_in_order_counterparties", func(t *testing.T) {
		sp := &OrderShippingPoint{
			ID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
			},
			Counterparty: ShippingPointCounterparty{ContactID: "ghost-port", Title: "Ghost"},
		}
		assert.Error(t, wsp.validateShippingPoint(0, sp, order))
	})

	t.Run("unsupported_task", func(t *testing.T) {
		sp := &OrderShippingPoint{
			ID: "SP1",
			ShippingPointBase: ShippingPointBase{
				Status:       ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{"bogus"}},
			},
			Counterparty: ShippingPointCounterparty{ContactID: "buyer1", Title: "Buyer"},
		}
		assert.Error(t, wsp.validateShippingPoint(0, sp, order))
	})
}

func TestOrderDbo_Validate_Remaining_Branches(t *testing.T) {
	t.Run("bad_countryIDsField", func(t *testing.T) {
		o := buildValidOrder()
		o.CountryIDs = []string{""}
		assert.Error(t, o.Validate())
	})

	t.Run("bad_spaceID", func(t *testing.T) {
		o := buildValidOrder()
		o.SpaceID = ""
		assert.Error(t, o.Validate())
	})

	t.Run("bad_spaceIDs", func(t *testing.T) {
		o := buildValidOrder()
		o.SpaceIDs = nil
		assert.Error(t, o.Validate())
	})

	t.Run("bad_userIDs", func(t *testing.T) {
		o := buildValidOrder()
		o.UserIDs = []string{""}
		assert.Error(t, o.Validate())
	})

	t.Run("bad_datesFields", func(t *testing.T) {
		o := buildValidOrder()
		o.Dates = []string{"not-a-date"}
		assert.Error(t, o.Validate())
	})

	t.Run("bad_withSegments", func(t *testing.T) {
		o := buildValidOrder()
		o.Segments = []*ContainerSegment{{}}
		assert.Error(t, o.Validate())
	})

	t.Run("bad_withOrderContacts", func(t *testing.T) {
		o := buildValidOrder()
		o.Contacts = nil
		assert.Error(t, o.Validate())
	})

	t.Run("bad_withOrderContainers_validateOrder", func(t *testing.T) {
		o := buildValidOrder()
		o.Containers = []*OrderContainer{{ID: ""}}
		assert.Error(t, o.Validate())
	})

	t.Run("bad_withShippingPoints_validateOrder", func(t *testing.T) {
		o := buildValidOrder()
		o.ShippingPoints[0].ID = ""
		assert.Error(t, o.Validate())
	})

	t.Run("bad_withContainerPoints_validateOrder", func(t *testing.T) {
		o := buildValidOrder()
		o.ContainerPoints[0].ContainerID = "ghost-container"
		assert.Error(t, o.Validate())
	})

	t.Run("contact_key_missing_from_keys", func(t *testing.T) {
		o := buildValidOrder()
		o.Keys = nil // drop contact keys
		assert.Error(t, o.Validate())
	})

	t.Run("validateDtoShippingPoints_tasks", func(t *testing.T) {
		o := buildValidOrder()
		// Set shipping point tasks to load, unload, drop
		o.ShippingPoints[0].Tasks = []ShippingPointTask{
			ShippingPointTaskLoad,
			ShippingPointTaskUnload,
			ShippingPointTaskDrop,
		}
		// Ensure counterparties exist for these roles
		o.Counterparties = append(o.Counterparties,
			&OrderCounterparty{ContactID: "loc1", Role: CounterpartyRoleDispatchPoint, Title: "Pick Location", CountryID: "US", Parent: &CounterpartyParent{ContactID: "buyer1", Role: CounterpartyRoleBuyer}},
			&OrderCounterparty{ContactID: "loc1", Role: CounterpartyRoleReceivePoint, Title: "Pick Location", CountryID: "US", Parent: &CounterpartyParent{ContactID: "buyer1", Role: CounterpartyRoleBuyer}},
			&OrderCounterparty{ContactID: "loc1", Role: CounterpartyRoleDropPoint, Title: "Pick Location", CountryID: "US", Parent: &CounterpartyParent{ContactID: "buyer1", Role: CounterpartyRoleBuyer}},
		)
		o.UpdateCalculatedFields()
		require.NoError(t, o.Validate())
	})

	t.Run("validateDtoShippingPoints_missing_location_counterparty", func(t *testing.T) {
		o := buildValidOrder()
		// Change PickPoint counterparty's role to Trucker so loc1 is present in contacts and counterparties,
		// but shipping point task "pick" cannot find PickPoint role for loc1.
		o.Counterparties[2].Role = CounterpartyRoleTrucker
		assert.Error(t, o.Validate())
	})

	t.Run("validateDtoCounterparties_missing_key", func(t *testing.T) {
		o := buildValidOrder()
		o.Counterparties = append(o.Counterparties,
			&OrderCounterparty{ContactID: "ghost-cp", Role: CounterpartyRoleTrucker, Title: "Ghost", CountryID: "US"},
		)
		assert.Error(t, o.Validate())
	})

	t.Run("validateDtoKeys_missing_contacts", func(t *testing.T) {
		o := buildValidOrder()
		o.Keys = append(o.Keys, getContactKey("ghost"))
		assert.Error(t, o.Validate())
	})

	t.Run("validateDtoKeys_missing_counterparty_direct", func(t *testing.T) {
		o := buildValidOrder()
		o.Contacts = append(o.Contacts, &OrderContact{ID: "c_extra", Title: "Extra", Type: briefs4contactus.ContactTypeCompany, CountryID: "US"})
		o.Keys = append(o.Keys, getContactKey("c_extra"))
		assert.Error(t, o.validateDtoKeys())
	})

	t.Run("validateWithSegments_validateOrder", func(t *testing.T) {
		o := buildValidOrder()
		o.Segments = []*ContainerSegment{{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C99",
				From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "loc1", Role: CounterpartyRoleDispatchPoint}, ShippingPointID: "SP1"},
				To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "loc2", Role: CounterpartyRoleReceivePoint}, ShippingPointID: "SP2"},
			},
		}}
		assert.Error(t, o.Validate())
	})

	t.Run("destination_country_missing_from_countryIDs", func(t *testing.T) {
		o := buildValidOrder()
		o.CountryIDs = []string{"US"} // missing GB
		assert.Error(t, o.Validate())
	})

	t.Run("cp_missing_parent_when_contact_has_parent", func(t *testing.T) {
		o := buildValidOrder()
		o.Counterparties[2].Parent = nil // loc1 has parentID "buyer1"
		assert.Error(t, o.Validate())
	})

	t.Run("cp_parent_mismatch", func(t *testing.T) {
		o := buildValidOrder()
		// Parent ContactID is port1, but contact loc1 has ParentID buyer1
		o.Counterparties[2].Parent = &CounterpartyParent{ContactID: "port1", Role: CounterpartyRolePortFrom}
		assert.Error(t, o.Validate())
	})

	t.Run("point_role_with_empty_contact_parentID", func(t *testing.T) {
		o := buildValidOrder()
		// loc1 has CounterpartyRolePickPoint. Clear contact parentID.
		o.Contacts[2].ParentID = ""
		o.Counterparties[2].Parent = nil
		assert.Error(t, o.Validate())
	})
}
