// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"

Frame shift_frame(Frame input) {
    input.readings[0].delta = -1 - input.readings[0].delta;
    input.readings[0].channel = 3u * input.readings[0].channel + 7u;
    input.readings[0].enabled = !input.readings[0].enabled;
    input.readings[1].quality ^= 63u;
    input.readings[1].marker += input.count;
    return input;
}

Envelope exchange_envelope(Envelope input) {
    const Envelope result = {{input.data[1], input.data[0]}, input.epoch + 1u};
    return result;
}

CompactBits invert_flags(CompactBits input) {
    input.flags ^= 31u;
    return input;
}
