//go:build !rarity_service

package app

import "fmt"

func(a *App) installNativeRarityService()error{
 return fmt.Errorf("native Rarity service bindings unavailable")
}
