package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&DeadlineReminders{},
	&MessageReminders{},
	&OpenReviewsRelease{},
	&OpenReviewDigest{},
	&OpenReviewsRace{},
	&NmtFinishExpired{},
	&NmtFinishRace{},
	&ParentDigest{},
	&CreateAdmin{},
	&PrototypeLocks{},
	&PrototypeMail{},
}
