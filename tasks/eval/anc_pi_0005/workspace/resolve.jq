. as $req
| $defaults[0] as $base
| ($views[0][$req.view] // {}) as $view
| ($req.patch // {}) as $patch
| {name: ($view.name // $base.name),
   density: ($patch.density // $view.density // $base.density),
   palette: ($base.palette + ($view.palette // {}) + ($patch.palette // {})),
   flags: ($base.flags + ($view.flags // {}) + ($patch.flags // {}) | with_entries(select(.value))) }
