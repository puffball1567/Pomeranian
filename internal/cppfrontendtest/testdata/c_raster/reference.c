// @koichiro file
// @spatial file
// @initcheck file
#include "cbss.h"
#include <stdio.h>

typedef struct Events {
    uint64_t first;
    unsigned count;
} Events;

static uint32_t receive(CbssContext *ui, const CbssRenderSurfaceEvent *event, void *data) {
    (void)ui;
    Events *events = data;
    if (events->count++ == 0) events->first = event->surface;
    return 0;
}

static int render(CbssContext *ui, CbssStyle *style, CbssRasterSurface *raster, Events *events) {
    const CbssRasterRegion region = {0, 0, 1, 1};
    const uint8_t pixels[] = {255, 0, 0, 255};
    const uint8_t short_row[] = {1};
    uint64_t revision = 0, id = 0;
    if (cbss_raster_surface_update_region(raster, region, short_row, sizeof short_row, 0) != CBSS_INVALID_ARGUMENT ||
        cbss_raster_surface_update_region(raster, region, pixels, sizeof pixels, 4) != CBSS_OK ||
        cbss_raster_surface_publish(raster, &revision) != CBSS_OK ||
        cbss_context_register_render_surface(ui, "canvas", receive, events, &id) != CBSS_OK) return -1;

    uint32_t node = cbss_context_add_render_surface(ui, CBSS_NODE_NONE, id, "surface");
    const CbssRect bounds = {0, 0, 32, 32};
    if (node == CBSS_NODE_NONE ||
        cbss_style_set_length(style, "width", CBSS_UNIT_PX, 32) != CBSS_OK ||
        cbss_style_set_length(style, "height", CBSS_UNIT_PX, 32) != CBSS_OK ||
        cbss_node_apply_style(ui, node, style, 0, 0) != CBSS_OK ||
        cbss_render_surface_canvas_draw_raster_surface(ui, id, raster, bounds, 1) != CBSS_OK ||
        cbss_render_surface_canvas_commit(ui, id, &revision) != CBSS_OK ||
        cbss_context_compute(ui, 32, 32) != CBSS_OK ||
        !events->count || events->count > 32 || events->first != id) return -2;

    int draws = 0;
    uint32_t count = cbss_context_paint_command_count(ui);
    for (uint32_t i = 0; i < count; ++i) {
        CbssPaintCommand command = {0};
        if (cbss_context_paint_command(ui, i, &command) != CBSS_OK) return -3;
        if (command.kind == CBSS_PAINT_DRAW_RASTER_SURFACE) ++draws;
    }
    if (cbss_context_unregister_render_surface(ui, id) != CBSS_OK) return -4;
    return draws;
}

int main(void) {
    Events events = {0};
    CbssRasterSurface *raster = NULL;
    if (cbss_raster_surface_create(32, 32, NULL, &raster) != CBSS_OK || !raster) return 1;
    CbssContext *ui = cbss_context_create();
    CbssStyle *style = cbss_style_create();
    int result = ui && style ? render(ui, style, raster, &events) : -5;
    if (style) cbss_style_destroy(style);
    if (ui) cbss_context_destroy(ui);
    cbss_raster_surface_destroy(raster);
    return printf("%d\n", result) < 0;
}
