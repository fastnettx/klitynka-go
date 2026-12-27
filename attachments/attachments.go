// Package attachments — файли задач і відповідей у приватному бакеті (заміна
// spatie/medialibrary). Рядок у таблиці attachments пишемо в транзакції дії, а файл
// у сховищі видаляємо лише після коміту: відкат не має лишати рядків без файлів.
package attachments

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

const (
	// Disk — диск для запису й читання; посилання підписує PublicDisk (хост у підписі S3).
	Disk       = "media"
	PublicDisk = "media_public"
	LinkTTL    = 15 * time.Minute
	// MaxKilobytes — 5 МБ, як у PHP (`max:5120`).
	MaxKilobytes = 5120
	// PhotoMaxKilobytes — фото розвʼязку до 10 МБ (StoreAnswerPhotoRequest::MAX_SIZE_KB):
	// знімок телефона більший за рисунок задачі.
	PhotoMaxKilobytes = 10240
)

// ImageMimes — розширення для rule.Mimes; ImageTypes — справжній тип за вмістом файла.
var (
	ImageMimes = []string{"png", "jpg", "jpeg", "webp"}
	ImageTypes = []string{"image/png", "image/jpeg", "image/webp"}
)

// IsImage — перевірка вмісту, а не імені: перейменований SVG чи HTML не пройде.
func IsImage(upload *web.Upload) bool {
	return slices.Contains(ImageTypes, upload.ContentType())
}

// IsImageContent — те саме для файла в памʼяті (імпорт тесту НМТ).
func IsImageContent(contents []byte) bool {
	return slices.Contains(ImageTypes, http.DetectContentType(contents))
}

// Owner — модель, до якої чіпляється файл.
type Owner struct {
	Type string
	ID   int64
}

// Of — власник для моделі T з id.
func Of[T any](id int64) Owner {
	return Owner{Type: model.MorphName[T](), ID: id}
}

func directory(owner Owner, collection string) string {
	return fmt.Sprintf("%s/%s-%d", collection, owner.Type, owner.ID)
}

// fileName генеруємо самі: ім'я від користувача ніколи не стає шляхом.
func fileName(extension string) string {
	return strings.ToLower(str.Random(32)) + "." + extension
}

// Count — скільки файлів у колекції власника.
func Count(ctx context.Context, owner Owner, collection string) (int, error) {
	return query(owner, collection).Count(ctx)
}

func query(owner Owner, collection string) *model.Builder[models.Attachment] {
	return model.Query[models.Attachment]().
		WhereEq("attachable_type", owner.Type).
		WhereEq("attachable_id", owner.ID).
		WhereEq("collection", collection)
}

// List — файли колекції в порядку додавання.
func List(ctx context.Context, owner Owner, collection string) ([]models.Attachment, error) {
	return query(owner, collection).OrderBy("position").OrderBy("id").Get(ctx)
}

// ListOf — файли колекції багатьох власників одного типу одним запитом, за
// власником і в порядку додавання (для сторінки з кількома задачами чи відповідями).
func ListOf(ctx context.Context, ownerType string, ownerIDs []int64, collection string) (map[int64][]models.Attachment, error) {
	byOwner := map[int64][]models.Attachment{}
	if len(ownerIDs) == 0 {
		return byOwner, nil
	}

	found, err := model.Query[models.Attachment]().
		WhereEq("attachable_type", ownerType).
		WhereIn("attachable_id", ownerIDs).
		WhereEq("collection", collection).
		OrderBy("position").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, attachment := range found {
		byOwner[attachment.AttachableID] = append(byOwner[attachment.AttachableID], attachment)
	}

	return byOwner, nil
}

// maxNameLength — колонка original_name; ім'я файла від клієнта буває будь-яким.
const maxNameLength = 255

// Stored — файл уже в сховищі, а рядка в attachments ще немає.
type Stored struct {
	owner      Owner
	collection string
	path       string
	name       string
	mimeType   string
	size       int64
}

// Put кладе завантажений файл у сховище. Викликати до транзакції: повільне сховище
// не тримає зʼєднання з базою й замки. Далі — Record у транзакції, а якщо вона не
// вдалася, Discard.
func Put(ctx context.Context, owner Owner, collection string, upload *web.Upload) (Stored, error) {
	extension, mimeType := upload.Extension(), upload.ContentType()
	path, err := upload.StoreAs(ctx, storage.Use(Disk), directory(owner, collection), fileName(extension))
	if err != nil {
		return Stored{}, err
	}

	return Stored{
		owner:      owner,
		collection: collection,
		path:       path,
		name:       originalName(upload.Name),
		mimeType:   mimeType,
		size:       upload.Size,
	}, nil
}

// PutImage кладе в сховище рисунок із памʼяті (імпорт тесту НМТ). ok=false — вміст не
// є рисунком дозволеного типу; імені файла не віримо.
func PutImage(ctx context.Context, owner Owner, collection, name string, contents []byte) (stored Stored, ok bool, err error) {
	mimeType := http.DetectContentType(contents)
	if !slices.Contains(ImageTypes, mimeType) {
		return Stored{}, false, nil
	}
	extension := strings.TrimPrefix(mimeType, "image/")
	target := path.Join(directory(owner, collection), fileName(extension))
	if err := storage.Use(Disk).Put(ctx, target, contents); err != nil {
		return Stored{}, true, err
	}

	return Stored{
		owner: owner, collection: collection, path: target,
		name: originalName(name), mimeType: mimeType, size: int64(len(contents)),
	}, true, nil
}

// Path — шлях файла в сховищі: викликач прибирає його, якщо транзакція відкотилася.
func (s Stored) Path() string { return s.path }

// originalName — лише для показу: валідний UTF-8 і не довше за колонку, інакше
// вставка впаде з 500.
func originalName(name string) string {
	name = strings.ToValidUTF8(name, "")
	if runes := []rune(name); len(runes) > maxNameLength {
		name = string(runes[:maxNameLength])
	}

	return name
}

// Record записує рядок у кінець колекції.
func (s Stored) Record(ctx context.Context) (models.Attachment, error) {
	position, err := nextPosition(ctx, s.owner, s.collection)
	if err != nil {
		return models.Attachment{}, err
	}

	attachment := models.Attachment{
		AttachableType: s.owner.Type,
		AttachableID:   s.owner.ID,
		Collection:     s.collection,
		Disk:           Disk,
		Path:           s.path,
		OriginalName:   s.name,
		MimeType:       s.mimeType,
		Size:           s.size,
		Position:       position,
	}

	return attachment, model.Create(ctx, &attachment)
}

// Discard прибирає файл, рядок якого так і не записали.
func (s Stored) Discard(ctx context.Context) {
	removeFiles(ctx, s.path)
}

func nextPosition(ctx context.Context, owner Owner, collection string) (int32, error) {
	last, err := query(owner, collection).Max[*int32](ctx, "position")
	if err != nil {
		return 0, err
	}
	if last == nil {
		return 1, nil
	}
	return *last + 1, nil
}

// CopyAll копіює файли колекції до іншого власника — нові файли й нові рядки в тому
// самому порядку. Якщо копіювання впало посередині, уже скопійовані файли прибираємо.
//
// Повертає шляхи нових файлів: якщо транзакція викликача потім відкотиться, їх
// прибирає він (рядки зникнуть разом із транзакцією, а файли — ні).
//
// Власник-джерело має бути заблокований викликачем або незмінним у транзакції.
func CopyAll(ctx context.Context, from, to Owner, collection string) (copied []string, err error) {
	sources, err := List(ctx, from, collection)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			removeFiles(ctx, copied...)
			copied = nil
		}
	}()

	disk := storage.Use(Disk)
	for _, source := range sources {
		target := path.Join(directory(to, collection), fileName(strings.TrimPrefix(path.Ext(source.Path), ".")))
		if err := disk.Copy(ctx, source.Path, target); err != nil {
			return copied, err
		}
		copied = append(copied, target)

		copy := models.Attachment{
			AttachableType: to.Type,
			AttachableID:   to.ID,
			Collection:     collection,
			Disk:           Disk,
			Path:           target,
			OriginalName:   source.OriginalName,
			MimeType:       source.MimeType,
			Size:           source.Size,
			Position:       source.Position,
		}
		if err := model.Create(ctx, &copy); err != nil {
			return copied, err
		}
	}

	return copied, nil
}

// Delete прибирає рядок зараз, а файл — після коміту.
func Delete(ctx context.Context, attachment *models.Attachment) error {
	if err := model.Delete(ctx, attachment); err != nil {
		return err
	}
	return removeAfterCommit(ctx, []string{attachment.Path})
}

// DeleteOf — заміна DeleteMediaOfModelsService: перед каскадним видаленням власників
// (у attachments немає зовнішнього ключа, каскад їх не зачепить) прибираємо їхні рядки
// в тій самій транзакції, а файли — після коміту. Відкат — і рядки, і файли на місці.
// ownerIDs — підзапит id власників типу ownerType.
func DeleteOf(ctx context.Context, ownerType string, ownerIDs *db.Query) error {
	rows := model.Query[models.Attachment]().
		WhereEq("attachable_type", ownerType).
		WhereIn("attachable_id", ownerIDs)

	// Видаляємо саме ті рядки, шляхи яких зібрали: рядок, закомічений між двома
	// запитами, інакше пішов би без свого файла.
	found, err := rows.Get(ctx)
	if err != nil || len(found) == 0 {
		return err
	}
	ids := make([]int64, len(found))
	paths := make([]string, len(found))
	for i, attachment := range found {
		ids[i], paths[i] = attachment.ID, attachment.Path
	}
	if _, err := model.Query[models.Attachment]().WhereIn("id", ids).Delete(ctx); err != nil {
		return err
	}
	return removeAfterCommit(ctx, paths)
}

func removeAfterCommit(ctx context.Context, paths []string) error {
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		removeFiles(ctx, paths...)
		return nil
	})
}

// RemoveFiles прибирає файли, рядки яких відкотилися разом із транзакцією (копії
// фото поверненої роботи, коли повернення впало вже після копіювання).
func RemoveFiles(ctx context.Context, paths ...string) {
	removeFiles(ctx, paths...)
}

// removeFiles не зупиняється на першій помилці: решта файлів теж має піти. Контекст
// без скасування: клієнт, що закрив вкладку, не має лишати файлів у бакеті.
func removeFiles(ctx context.Context, paths ...string) {
	ctx = context.WithoutCancel(ctx)
	disk := storage.Use(Disk)
	for _, p := range paths {
		if err := disk.Delete(ctx, p); err != nil {
			laravel.Report(ctx, fmt.Errorf("deleting attachment file %s: %w", p, err))
		}
	}
}

// URL — підписане посилання на 15 хвилин або nil, якщо підписати не вдалося
// (список задач усе одно віддаємо, рисунок покаже «зараз недоступний»).
func URL(ctx context.Context, attachment models.Attachment) *string {
	url, err := storage.Use(PublicDisk).TemporaryURL(ctx, attachment.Path, LinkTTL)
	if err != nil {
		laravel.Report(ctx, fmt.Errorf("signing attachment %d: %w", attachment.ID, err))
		return nil
	}
	return &url
}

// Props — рисунок для сторінки, як AttachmentResource у PHP.
type Props struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	FileName string    `json:"file_name"`
	MimeType string    `json:"mime_type"`
	Size     int64     `json:"size"`
	URL      *string   `json:"url"`
	Created  time.Time `json:"created_at"`
}

// ToProps — ім'я без розширення, як `usingName(pathinfo(..., FILENAME))`.
func ToProps(ctx context.Context, attachment models.Attachment) Props {
	return Props{
		ID:       attachment.ID,
		Name:     strings.TrimSuffix(attachment.OriginalName, path.Ext(attachment.OriginalName)),
		FileName: attachment.OriginalName,
		MimeType: attachment.MimeType,
		Size:     attachment.Size,
		URL:      URL(ctx, attachment),
		Created:  attachment.CreatedAt,
	}
}
