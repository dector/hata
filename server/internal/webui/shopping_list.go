package webui

func shoppingListCompletedCount(items []ShoppingItemData) int {
	count := 0
	for _, item := range items {
		if item.Checked {
			count++
		}
	}
	return count
}
