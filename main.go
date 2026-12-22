package main

import (
	"demo/password/account"
	"demo/password/files"
	"fmt"

	"github.com/fatih/color"
)

func showMenu() int {
	color.Green("1. создать аккаунт")
	color.Blue("2. найти аккаунт")
	color.Cyan("3. удалить аккаунт")
	color.Red("4. выход")

	var res int
	fmt.Scanln(&res)
	return res
}

func main() {
	dataDb := files.NewJsonDb("data.json")
	vault := account.NewVault(dataDb)
Menu:
	for {

		variant := showMenu()

		switch variant {
		case 1:
			createAccount(vault)
		case 2:
			searchAccount(vault)
		case 3:
			deleteAccount(vault)
		case 4:
			exit()
			break Menu
		default:
			fmt.Println("Нет такого пунка в меню")
		}

	}

}

func createAccount(vault *account.VaultWithDb) {
	login := promptData("Введите логин")
	password := promptData("Введите пароль")
	url := promptData("Введите URL")

	myAccount, err := account.NewAccountWithTimeStamp(login, password, url)

	if err != nil {
		fmt.Println("Хана!")
		return
	}

	vault.AddAccount(*myAccount)

}

func exit() {
	fmt.Println("Пока!")
}

func searchAccount(vault *account.VaultWithDb) {
	// пакет strings и функция которая ищет по подстроке

	url := promptData("Введите URL для поиска")
	accounts := vault.FindAccountsByUrl(url)
	if len(accounts) == 0 {
		color.Red("Аккаунтов не найдено")
	}
	for _, account := range accounts {
		account.Output()
	}
}

func deleteAccount(vault *account.VaultWithDb) {
	url := promptData("Введите URL для поиска")
	isDeleted := vault.DeleteAccountByUrl(url)
	if isDeleted {
		color.Green("Удалено")
	} else {
		color.Red("Не найдено")
	}
}

func promptData(prompt ...string) string {
	for i, line := range prompt {
		if i == len(prompt)-1 {
			fmt.Printf("%v: ", line)
		} else {
			fmt.Println(line)
		}
	}
	var res string
	fmt.Scanln(&res)
	return res
}
