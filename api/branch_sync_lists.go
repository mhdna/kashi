package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	db "github.com/mhdna/kashi/db/sqlc"
)

// Price and discount lists sync to a branch as a whole list at a time, items
// included, rather than as a stream of item-level deltas.
//
// That shape is deliberate. kashi-pos has no tombstone mechanism -- an
// incremental feed can say "this row changed" but has no way to say "this row
// is gone", and the till's other pulled entities either carry an is_active
// flag or are reconciled by the periodic full-mirror check. An item removed
// from a list is neither: there is no row left to carry a flag. Sending the
// full item set lets the till apply a list as a replace-in-transaction, so a
// removal is expressed simply by the item's absence.
//
// The cost is that a large list is re-sent whenever any one of its prices
// changes. That is acceptable because the list's updated_at only moves when
// something in it actually changed (the triggers in 000094), so a steady
// state re-sends nothing at all.

type syncPriceListItem struct {
	ProductVariantUID uuid.UUID `json:"product_variant_uid"`
	Price             int64     `json:"price"`
}

type syncPriceList struct {
	UID       uuid.UUID           `json:"uid"`
	Name      string              `json:"name"`
	IsActive  bool                `json:"is_active"`
	IsDefault bool                `json:"is_default"`
	IsSpecial bool                `json:"is_special"`
	ValidFrom time.Time           `json:"valid_from"`
	ValidTo   time.Time           `json:"valid_to"`
	UpdatedAt time.Time           `json:"updated_at"`
	Items     []syncPriceListItem `json:"items"`
}

type syncDiscountListItem struct {
	ProductVariantUID uuid.UUID `json:"product_variant_uid"`
	Discount          int16     `json:"discount"`
	// The deal the variant is on (000201), one of the list's Deals; a row
	// with a deal has discount 0, so a till that predates deals sells it at
	// its list price -- the deal replaces the discount there too.
	DealUID *uuid.UUID `json:"deal_uid,omitempty"`
	// What the variant gets outside a set, in place of the deal's fallback
	// (000216); absent for the deal's own. Its own field, not Discount, so a
	// till that predates it gives the deal's fallback rather than stacking
	// a discount on the deal.
	DealFallbackPercent *int16 `json:"deal_fallback_percent,omitempty"`
}

// A deal's terms, sent with every list whose rows name it. See 000201 for
// what each kind means.
type syncDeal struct {
	UID         uuid.UUID `json:"uid"`
	Name        string    `json:"name"`
	Kind        string    `json:"kind"`
	BuyQty      int32     `json:"buy_qty"`
	GetQty      int32     `json:"get_qty"`
	Percent     int16     `json:"percent"`
	BundlePrice int64     `json:"bundle_price"`
	// What units outside a set get (000205); 0 for none.
	FallbackPercent int16 `json:"fallback_percent"`
	// The fallback is only for a cart that makes no set (000207).
	FallbackOnlyWithoutSet bool `json:"fallback_only_without_set"`
}

// A discount that applies only when the cashier sells the variant as the
// named sale option (000199). The option travels by name: a till has no copy
// of kashi's sale_options ids.
type syncDiscountListOptionItem struct {
	ProductVariantUID uuid.UUID `json:"product_variant_uid"`
	SaleOption        string    `json:"sale_option"`
	Discount          int16     `json:"discount"`
	// The deal the option gives in place of a percent (000271).
	DealUID *uuid.UUID `json:"deal_uid,omitempty"`
	// The list asks this option itself, in place of the product's own (000271).
	Asks      bool  `json:"asks,omitempty"`
	SortOrder int32 `json:"sort_order,omitempty"`
}

type syncDiscountList struct {
	UID       uuid.UUID              `json:"uid"`
	Name      string                 `json:"name"`
	IsActive  bool                   `json:"is_active"`
	IsDefault bool                   `json:"is_default"`
	IsSpecial bool                   `json:"is_special"`
	ValidFrom time.Time              `json:"valid_from"`
	ValidTo   time.Time              `json:"valid_to"`
	UpdatedAt time.Time              `json:"updated_at"`
	Items     []syncDiscountListItem `json:"items"`
	// A separate field rather than more Items so a till that predates sale
	// options ignores them instead of reading them as plain discounts.
	OptionItems []syncDiscountListOptionItem `json:"option_items"`
	Deals       []syncDeal                   `json:"deals"`
}

// A list the till must stop using (switched off, or the branch was taken off
// it) goes as active with no items, not as inactive. Tills delete a list sent
// inactive, and that fails once it has sales, because their invoice lines point
// at it. The failure rolls back the whole pull, so the branch's other list never
// arrives and the till retries forever. An empty list prices nothing and can
// always be applied; it can go back to is_active once every till keeps the row.
func (server *Server) priceListsForBranchSync(ctx *gin.Context, branchID int64, since time.Time) ([]syncPriceList, error) {
	lists, err := server.store.ListPriceListsForBranchSync(ctx, db.ListPriceListsForBranchSyncParams{
		BranchID:  branchID,
		UpdatedAt: since,
	})
	if err != nil {
		return nil, err
	}

	out := make([]syncPriceList, 0, len(lists))
	for _, l := range lists {
		entry := syncPriceList{
			UID:       l.Uid,
			Name:      l.Name,
			IsActive:  true,
			IsDefault: l.IsDefault,
			IsSpecial: l.IsSpecial,
			ValidFrom: l.ValidFrom,
			ValidTo:   l.ValidTo,
			UpdatedAt: l.UpdatedAt,
			Items:     []syncPriceListItem{},
		}
		if l.IsActive {
			rows, err := server.store.ListPriceListItemsForSync(ctx, l.ID)
			if err != nil {
				return nil, err
			}
			for _, r := range rows {
				entry.Items = append(entry.Items, syncPriceListItem{
					ProductVariantUID: r.ProductVariantUid,
					Price:             r.Price,
				})
			}
		}
		out = append(out, entry)
	}

	// Lists the branch was taken off go to it empty, so its till stops
	// pricing from them (000206).
	removed, err := server.store.ListPriceListsRemovedFromBranch(ctx, db.ListPriceListsRemovedFromBranchParams{
		BranchID: branchID, Since: since,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range removed {
		out = append(out, syncPriceList{UID: r.Uid, Name: r.Name, IsActive: true, UpdatedAt: r.RemovedAt, Items: []syncPriceListItem{}})
	}
	return out, nil
}

func (server *Server) discountListsForBranchSync(ctx *gin.Context, branchID int64, since time.Time) ([]syncDiscountList, error) {
	lists, err := server.store.ListDiscountListsForBranchSync(ctx, db.ListDiscountListsForBranchSyncParams{
		BranchID:  branchID,
		UpdatedAt: since,
	})
	if err != nil {
		return nil, err
	}

	out := make([]syncDiscountList, 0, len(lists))
	for _, l := range lists {
		entry := syncDiscountList{
			UID:         l.Uid,
			Name:        l.Name,
			IsActive:    true,
			IsDefault:   l.IsDefault,
			IsSpecial:   l.IsSpecial,
			ValidFrom:   l.ValidFrom,
			ValidTo:     l.ValidTo,
			UpdatedAt:   l.UpdatedAt,
			Items:       []syncDiscountListItem{},
			OptionItems: []syncDiscountListOptionItem{},
			Deals:       []syncDeal{},
		}
		if l.IsActive {
			rows, err := server.store.ListDiscountListItemsForSync(ctx, l.ID)
			if err != nil {
				return nil, err
			}
			for _, r := range rows {
				item := syncDiscountListItem{
					ProductVariantUID: r.ProductVariantUid,
					Discount:          r.Discount,
				}
				if r.DealUid.Valid {
					item.DealUID = &r.DealUid.UUID
				}
				if r.DealUid.Valid && r.DealFallbackPercent.Valid {
					item.DealFallbackPercent = &r.DealFallbackPercent.Int16
				}
				entry.Items = append(entry.Items, item)
			}
			deals, err := server.store.ListDealsForDiscountListSync(ctx, l.ID)
			if err != nil {
				return nil, err
			}
			for _, d := range deals {
				entry.Deals = append(entry.Deals, syncDeal{
					UID: d.Uid, Name: d.Name, Kind: d.Kind, BuyQty: d.BuyQty,
					GetQty: d.GetQty, Percent: d.Percent, BundlePrice: d.BundlePrice,
					FallbackPercent: d.FallbackPercent, FallbackOnlyWithoutSet: d.FallbackOnlyWithoutSet,
				})
			}
			optionRows, err := server.store.ListDiscountListOptionItemsForSync(ctx, l.ID)
			if err != nil {
				return nil, err
			}
			for _, r := range optionRows {
				item := syncDiscountListOptionItem{
					ProductVariantUID: r.ProductVariantUid,
					SaleOption:        r.SaleOption,
					Discount:          r.Discount,
				}
				if r.DealUid.Valid {
					item.DealUID = &r.DealUid.UUID
				}
				if r.Asks {
					item.Asks, item.SortOrder = true, r.SortOrder
				}
				entry.OptionItems = append(entry.OptionItems, item)
			}
		}
		out = append(out, entry)
	}

	// As for price lists: a list the branch was taken off goes empty.
	removed, err := server.store.ListDiscountListsRemovedFromBranch(ctx, db.ListDiscountListsRemovedFromBranchParams{
		BranchID: branchID, Since: since,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range removed {
		out = append(out, syncDiscountList{
			UID: r.Uid, Name: r.Name, IsActive: true, UpdatedAt: r.RemovedAt,
			Items: []syncDiscountListItem{}, OptionItems: []syncDiscountListOptionItem{}, Deals: []syncDeal{},
		})
	}
	return out, nil
}
