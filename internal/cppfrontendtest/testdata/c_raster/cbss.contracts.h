// @allocator surfaces::context { alloc: cbss_context_create, free: cbss_context_destroy }
// @allocator surfaces::raster { alloc: cbss_raster_surface_create, free: cbss_raster_surface_destroy }
// @allocator surfaces::style { alloc: cbss_style_create, free: cbss_style_destroy }
// @contract cbss_raster_surface_create { borrows: $3 $4 }
// @contract cbss_raster_surface_update_region { borrows: $1 $3 }
// @contract cbss_raster_surface_publish { borrows: $1 $2 }
// @contract cbss_context_register_render_surface { borrows: $1 $2 $5 }
// @contract cbss_context_unregister_render_surface { borrows: $1 }
// @contract cbss_context_add_render_surface { borrows: $1 $4 }
// @contract cbss_render_surface_canvas_draw_raster_surface { borrows: $1 $3 }
// @contract cbss_render_surface_canvas_commit { borrows: $1 $3 }
// @contract cbss_context_compute { borrows: $1 }
// @contract cbss_context_paint_command_count { borrows: $1 }
// @contract cbss_context_paint_command { borrows: $1 $3 }
// @contract cbss_style_set_length { borrows: $1 $2 }
// @contract cbss_node_apply_style { borrows: $1 $3 }
