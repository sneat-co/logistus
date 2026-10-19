package facade4logist

import (
	"context"
	"fmt"
	"strings"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/contactus/backend/dal4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/strongo/slice"
	"github.com/strongo/strongoapp/with"
	"github.com/strongo/validation"
)

// SetOrderCounterparties sets order Contacts
func SetOrderCounterparties(
	ctx facade.ContextWithUser,
	request dto4logist.SetOrderCounterpartiesRequest,
) (orderCounterparties []*dbo4logist.OrderCounterparty, err error) {
	//for i := range request.Contacts {
	//	request.Contacts[i].Instructions = strings.TrimSpace(request.Contacts[i].Instructions)
	//}
	userCtx := ctx.User()
	err = RunOrderWorker(ctx, request.OrderRequest, func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *OrderWorkerParams) (err error) {
		orderCounterparties, err = setOrderCounterpartyTxWorker(ctx, userCtx.GetUserID(), tx, params, request)
		return
	})
	return orderCounterparties, err
}

func setOrderCounterpartyTxWorker(
	ctx context.Context,
	userID string,
	tx dal.ReadwriteTransaction,
	params *OrderWorkerParams,
	request dto4logist.SetOrderCounterpartiesRequest,
) (orderCounterparties []*dbo4logist.OrderCounterparty, err error) {
	if slice.Index(params.SpaceWorkerParams.Space.Data.UserIDs, userID) < 0 {
		return nil, facade.ErrUnauthorized
	}
	order := params.Order
	recordsToGet := []record.Record{
		order.Record, // we need to get an order record for updating
		// And we need to get all Contacts that are going to be added as Contacts
	}

	contactsByID := make(map[string]dal4contactus.ContactEntry, len(request.Counterparties))
	for _, counterparty := range request.Counterparties {
		if _, ok := contactsByID[counterparty.ContactID]; !ok {
			contact := dal4contactus.NewContactEntry(request.SpaceID, counterparty.ContactID)
			contactsByID[counterparty.ContactID] = contact
			recordsToGet = append(recordsToGet, contact.Record)
		}
	}

	if err := tx.GetMulti(ctx, recordsToGet); err != nil {
		return nil, fmt.Errorf("failed to get order or contact records: %w", err)
	}

	for _, counterparty := range request.Counterparties {
		_, orderCounterparty := order.Dto.GetCounterpartyByRoleAndContactID(counterparty.Role, counterparty.ContactID)
		contact := contactsByID[counterparty.ContactID]
		if orderCounterparty != nil {
			if counterparty.RefNumber != "" {
				orderCounterparty.RefNumber = strings.TrimSpace(counterparty.RefNumber)
			}
			continue
		}

		_, orderContact := order.Dto.GetContactByID(counterparty.ContactID)
		isNewOrderContact := orderContact == nil
		if isNewOrderContact {
			orderContact = &dbo4logist.OrderContact{
				ID:        counterparty.ContactID,
				Type:      contact.Data.Type,
				Title:     contact.Data.Title,
				ParentID:  contact.Data.ParentID,
				CountryID: contact.Data.CountryID,
			}
			if orderContact.CountryID == "" {
				if counterparty.Role == dbo4logist.CounterpartyRoleShip {
					orderContact.CountryID = with.UnknownCountryID
				} else {
					return nil, validation.NewErrBadRecordFieldValue("contact.Data.CountryID", "only contacts with type=ship can have empty country ContactID")
				}
			}
			order.Dto.Contacts = append(order.Dto.Contacts, orderContact)
			params.Changed.Contacts = true

		}
		newCounterparty := &dbo4logist.OrderCounterparty{
			ContactID: contact.ID,
			CountryID: contact.Data.CountryID,
			Title:     contact.Data.Title,
			Role:      counterparty.Role,
			RefNumber: strings.TrimSpace(counterparty.RefNumber),
		}
		if contact.Data.ParentID != "" {
			parentRole := getParentRoleByChildRole(newCounterparty.Role)
			if parentRole == "" {
				return nil, fmt.Errorf("unsupported child counterparty role: %s", newCounterparty.Role)
			}
			newCounterparty.Parent = &dbo4logist.CounterpartyParent{
				ContactID: contact.Data.ParentID,
				Role:      parentRole,
			}
			if isNewOrderContact {
				if err := setOrderCounterpartyParent(ctx, tx, order, contact.Data.ParentID, newCounterparty); err != nil {
					return nil, err
				}
			}
		}

		orderCounterparties = append(orderCounterparties, newCounterparty)
		var i int
		var oldCounterparty *dbo4logist.OrderCounterparty
		if counterparty.Role != dbo4logist.CounterpartyRoleShippingLine {
			i, oldCounterparty = order.Dto.GetCounterpartyByRole(counterparty.Role)
		}
		if i < 0 {
			order.Dto.Counterparties = append(order.Dto.Counterparties, newCounterparty)
		} else {
			// Replace oldCounterparty by newCounterparty
			order.Dto.Counterparties[i] = newCounterparty

			// Removes oldContact by index from order.Data.Contacts if it is not used by other counterparties
			if oldCounterparty != nil && newCounterparty.ContactID != oldCounterparty.ContactID && len(order.Dto.GetCounterpartiesByContactID(oldCounterparty.ContactID)) == 0 {
				if j, _ := order.Dto.GetContactByID(oldCounterparty.ContactID); j >= 0 {
					order.Dto.Contacts = append(order.Dto.Contacts[:j], order.Dto.Contacts[j+1:]...)
					params.Changed.Contacts = true
				}
			}
		}
	}

	order.Dto.UpdateKeys()
	if err := order.Dto.Validate(); err != nil {
		return nil, fmt.Errorf("order record is not valid: %w", err)
	}

	params.Changed.Counterparties = true
	return orderCounterparties, nil
}

func getParentRoleByChildRole(childRole dbo4logist.CounterpartyRole) dbo4logist.CounterpartyRole {
	switch childRole {
	case dbo4logist.CounterpartyRoleShip:
		return dbo4logist.CounterpartyRoleShippingLine
	default:
		return ""
	}
}
func setOrderCounterpartyParent(
	ctx context.Context,
	tx dal.ReadwriteTransaction,
	order dbo4logist.Order,
	parentID string,
	childCounterparty *dbo4logist.OrderCounterparty,
) error {
	parentRole := getParentRoleByChildRole(childCounterparty.Role)
	if parentRole == "" {
		return fmt.Errorf("unsupported child counterparty role: %s", childCounterparty.Role)
	}
	_, parentCounterparty := order.Dto.GetCounterpartyByRoleAndContactID(parentRole, parentID)
	if parentCounterparty != nil {
		return nil
	}
	_, parentOrderContact := order.Dto.GetContactByID(parentID)
	if parentOrderContact == nil {
		parentContact := dal4contactus.NewContactEntry(order.Dto.SpaceID, parentID)
		if err := tx.Get(ctx, parentContact.Record); err != nil {
			return fmt.Errorf("failed to get parent contact record: %w", err)
		}
		parentOrderContact = &dbo4logist.OrderContact{
			ID:        parentContact.ID,
			Type:      parentContact.Data.Type,
			Title:     parentContact.Data.Title,
			CountryID: parentContact.Data.CountryID,
		}
		order.Dto.Contacts = append(order.Dto.Contacts, parentOrderContact)
	}
	order.Dto.Counterparties = append(order.Dto.Counterparties, &dbo4logist.OrderCounterparty{
		ContactID: parentOrderContact.ID,
		Role:      parentRole,
		Title:     parentOrderContact.Title,
		CountryID: parentOrderContact.CountryID,
	})
	return nil
}
