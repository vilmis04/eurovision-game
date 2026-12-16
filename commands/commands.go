package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&ShowGame{},
	&UpdateGameSettings{},
	&ListCountries{},
	&UpdateCountry{},
}
