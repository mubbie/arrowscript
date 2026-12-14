{{
// @ts-nocheck
function unescapeQuoted(raw) {
  if (!raw.includes("\\")) {
    return raw;
  }
  let out = "";
  for (let i = 0; i < raw.length; i++) {
    if (raw[i] === "\\" && i + 1 < raw.length && (raw[i + 1] === "\"" || raw[i + 1] === "\\")) {
      i++;
      out += raw[i];
    } else {
      out += raw[i];
    }
  }
  return out;
}
}}

File = "\uFEFF"? leading:LeadingLine* _ decl:DiagramDecl _ rest:RestLine* !. {
  const statements = [];
  for (const item of leading) {
    if (item !== null) {
      statements.push(item);
    }
  }
  for (const item of rest) {
    if (item !== null) {
      statements.push(item);
    }
  }
  return { type: "diagram", diagramType: decl, statements };
}

LeadingLine = _ comment:Comment? _ NL {
  return comment;
}

RestLine = NL line:Line {
  return line;
}

DiagramDecl = "diagram:" _ kind:DiagramType {
  return kind;
}

DiagramType = "flow" / "tree" / "sequence"

Line = _ stmt:Statement? _ {
  return stmt;
}

Statement = Comment / IdentStmt / QuotedEdge

Comment = "#" text:$(([^\r\n]+ / "\r"+ !"\n")*) {
  return { type: "comment", text };
}

IdentStmt = id:Identifier _ tail:IdentTail {
  if (tail.isNode) {
    return { type: "node", id, label: tail.label };
  }
  return {
    type: "edge",
    from: id,
    to: tail.to,
    arrow: tail.arrow,
    label: tail.label,
    style: tail.style,
  };
}

IdentTail = NodeTail / EdgeTail

NodeTail = "=" _ label:QuotedLabel {
  return { isNode: true, label };
}

EdgeTail = arrow:Arrow _ to:NodeRef _ label:Label? style:Style? {
  return {
    isNode: false,
    arrow,
    to,
    label: label ?? null,
    style: style ?? null,
  };
}

QuotedEdge = from:QuotedLabel _ tail:EdgeTail {
  return {
    type: "edge",
    from,
    to: tail.to,
    arrow: tail.arrow,
    label: tail.label,
    style: tail.style,
  };
}

NodeRef = Identifier / QuotedLabel

Arrow = "->" / "<->"

Label = ":" _ text:LabelText _ {
  return text;
}

Style = "[" kind:StyleType "]" _ {
  return kind;
}

StyleType = "success" / "danger" / "warning" / "info" / "loop"

QuotedLabel = "\"" raw:$QuotedText "\"" {
  return unescapeQuoted(raw);
}

QuotedText = (Escape / [^"\\\r\n]+ / "\r"+ !"\n" / "\\")*

Escape = "\\\\" / "\\\""

LabelText = QuotedLabel / UnquotedLabel

UnquotedLabel = raw:$(([^["\r\n]+ / "\r"+ !"\n")+) {
  return raw.replace(/[ \t]+$/, "");
}

Identifier = $([\p{L}\p{Nl}_]u [\p{L}\p{M}\p{N}\p{Pc}_]u*)

_ = [ \t]*

NL = "\r"* "\n"
