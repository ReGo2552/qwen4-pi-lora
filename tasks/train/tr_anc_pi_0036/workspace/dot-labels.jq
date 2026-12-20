include "legacy";
 . as $labels |
(["digraph {"] + [range(0;($labels|length)) as $i |
 "  n\($i) [label="+(([34]|implode)+$labels[$i]+([34]|implode))+"];"] + ["}"]) | join("\n")
