package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&DeadlineReminders{},
	&ParentDigest{},
	&CreateAdmin{},
	&PrototypeLocks{},
	&PrototypeMail{},
}
