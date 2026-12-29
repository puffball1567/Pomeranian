// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"

Packet advance_packet(Packet packet) {
    packet.counter += packet.grid[1][2];
    packet.points[0].y = packet.points[1].x;
    packet.sample += packet.tag;
    packet.suffix += packet.tag;
    return packet;
}

int32_t packet_score(Packet packet) {
    return packet.counter + packet.marker + packet.points[0].y + packet.sample + packet.suffix;
}
