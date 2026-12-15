package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "development", Run: development, WithoutEvents: true},
}
