package webui

import "net/url"

func shoppingListCompletedCount(items []ShoppingItemData) int {
	count := 0
	for _, item := range items {
		if item.Checked {
			count++
		}
	}
	return count
}

func shoppingItemActionPath(data ShoppingListPageData, item ShoppingItemData, action string) string {
	return shoppingListHousePath(ShoppingListPath(data.List.ID)+"/items/"+url.PathEscape(item.ID)+"/"+action, data.House.ID)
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
