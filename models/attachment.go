package models

import "time"

// Tipos aceitos em anexos, checados pelo conteúdo do arquivo e não pelo nome.
var AttachmentTypes = []string{"pdf", "png", "jpg", "gif", "webp", "txt"}

const AttachmentMaxKB = 5120

// AttachmentUploadLimit cabe 5 arquivos no tamanho máximo mais o texto; o padrão do framework (16 MiB) recusaria um envio válido com 413.
const AttachmentUploadLimit = 26 << 20

type Attachment struct {
	ID           int64     `json:"id"`
	CommentID    int64     `json:"comment_id"`
	Path         string    `json:"-"`
	OriginalName string    `json:"original_name"`
	Mime         string    `json:"mime"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Comment *Comment `json:"comment,omitzero" model:"belongs_to"`
}
