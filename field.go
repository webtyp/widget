package widget

// fieldClassName is the class-prefix literal of the shared form field — the
// single place the string is written. Every consumer, tests included, must
// reach the value through the exported constant, never by typing it again.
const fieldClassName = "vy-field"

// NameField is the shared anatomy of the form field.
//
// It is emitted by webtyp.com/form (which builds the markup) and
// styled by webtyp.com/components/fieldset (which is the global skin
// of the forms). It lives here because it crosses the boundary between these
// two libraries, and neither can own it without the other depending on it.
const NameField = Name(fieldClassName)

// Parts of the field. The names are generic by design: Part is local to its
// widget and only becomes a class through a Name, so "label" here produces
// fieldClassName + "__label" and never collides with the "label" of another
// widget.
const (
	PartLabel    = Part("label")
	PartInput    = Part("input")
	PartTextarea = Part("textarea")
	// PartSelect is carried by a <select> besides PartInput: the native option
	// list (its picker) can only be styled on a select, so the rules for it
	// must not reach the text inputs that share PartInput.
	PartSelect         = Part("select")
	PartError          = Part("error")
	PartRadioGroup     = Part("radio-group")
	PartRadioOption    = Part("radio-option")
	PartRadioNative    = Part("radio-native")
	PartCheckOption    = Part("check-option")
	PartCheckNative    = Part("check-native")
	PartCheckUnchecked = Part("check-unchecked")
	PartCheckChecked   = Part("check-checked")
	PartSubmit         = Part("submit")
	// PartReveal is the show/hide toggle button a masked input (input.Masked)
	// draws inside itself. form emits it only when the field is masked;
	// fieldset styles it (the eye glyph, positioned inside the control) and
	// switches it via the existing Selected state (revealed = selected).
	PartReveal = Part("reveal")
	// PartForm is the <form> element that wraps the field stack. form emits it;
	// the fieldset skin styles it as the one place the inter-field rhythm
	// lives (a gap on the container, so the ends do not double the way
	// per-field margins would).
	PartForm = Part("form")
	// PartLabelRow is the line that holds a field's label and, when the field
	// has Help (model's Field.Help), the help button beside it. form emits it;
	// the help text itself opens under the control (see components/tapinfotip).
	PartLabelRow = Part("label-row")
	// PartPhone is the row that holds a phone field's prefix select and its number box;
	// PartPrefix and PartNumber are those two controls (both also carry PartInput).
	PartPhone  = Part("phone")
	PartPrefix = Part("prefix")
	PartNumber = Part("number")
	// PartColor is the row that holds a colour field: PartSwatch, the label that shows the colour and opens the
	// browser's palette (PartColorNative, the <input type=color>, visually hidden but focusable), and the box with
	// its code (it also carries PartInput).
	PartColor       = Part("color")
	PartSwatch      = Part("swatch")
	PartColorNative = Part("color-native")
	// PartFileZone is a file field (input.FileKind): the box a person drops files on, holding its tiles. PartFilePicker
	// is its «File» tile, a label around PartFileNative (the <input type=file>, visually hidden but focusable): one
	// click chooses files (WCAG 2.2 2.5.7); PartFilePickerIcon is the clip on it. PartFileHint says files can be
	// dropped too. PartFileList holds one PartFileRow per chosen file with its name and how its upload went.
	PartFileZone       = Part("file-zone")
	PartFilePicker     = Part("file-picker")
	PartFilePickerIcon = Part("file-picker-icon")
	PartFileHint       = Part("file-hint")
	PartFileNative     = Part("file-native")
	PartFileList       = Part("file-list")
	PartFileRow        = Part("file-row")
)
