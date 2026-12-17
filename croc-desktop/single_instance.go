package main

import "github.com/wailsapp/wails/v3/pkg/application"

// singleInstanceOptions makes a second launch exit and raise the first
// window via focus (which may be nil before the window exists).
func singleInstanceOptions(focus func()) *application.SingleInstanceOptions {
	return &application.SingleInstanceOptions{
		UniqueID: "com.croc-desktop.app",
		OnSecondInstanceLaunch: func(application.SecondInstanceData) {
			if focus != nil {
				focus()
			}
		},
	}
}
