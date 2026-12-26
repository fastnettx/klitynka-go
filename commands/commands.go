package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&DeadlineReminders{},
	&MessageReminders{},
	&ParentDigest{},
	&CreateAdmin{},
	&PrototypeLocks{},
	&PrototypeMail{},
}
