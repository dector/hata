package webui

import "net/url"

func shoppingItemRowActionPath(data ShoppingItemRowData, item ShoppingItemData, action string) string {
	return shoppingListHousePath(ShoppingListPath(data.ListID)+"/items/"+url.PathEscape(item.ID)+"/"+action, data.HouseID)
}

func shoppingItemCheckLabel(item ShoppingItemData) string {
	if item.Checked {
		return "Mark " + item.Name + " not done"
	}
	return "Mark " + item.Name + " done"
}

func shoppingItemStatusLabel(item ShoppingItemData) string {
	if item.Checked {
		return "Completed"
	}
	return "Not completed"
}
