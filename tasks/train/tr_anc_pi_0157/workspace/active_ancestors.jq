def prepare:
 ([.directories|to_entries[]|select(.value.root==1 or .value.root==true)|.key]|last // 0) as $from
 | {files,sections:[.directories[]|.sections[]]};
