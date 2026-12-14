File        = _ DiagramDecl _ (NL Statement* LastLine?)? !.

DiagramDecl = "diagram:" _ DiagramType

DiagramType = "flow" / "tree" / "sequence"

Statement   = LastLine NL

LastLine    = _ (Comment / NodeDef / EdgeDef)? _

Comment     = "#" (!NL .)*

NodeDef     = Identifier _ "=" _ QuotedLabel

EdgeDef     = NodeRef _ Arrow _ NodeRef Label? Style?

NodeRef     = Identifier / QuotedLabel

Arrow       = "->" / "<->"

Label       = _ ":" _ LabelText

Style       = _ "[" StyleType "]"

StyleType   = "success" / "danger" / "warning" / "info" / "loop"

QuotedLabel = "\"" QuotedText "\""

QuotedText  = (Escape / (!("\"" / NL) .))*

Escape      = "\\\""

LabelText   = QuotedLabel / (!("[" / "\"" / NL) .)+

Identifier  = [a-zA-Z_] [a-zA-Z0-9_]*

_           = [ \t]*

NL          = "\r\n" / "\n"
