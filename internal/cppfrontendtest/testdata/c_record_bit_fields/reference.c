// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdio.h>

int main(void) {
    for (int32_t i = 0; i < 32; ++i) {
        const int32_t delta = i % 16 - 8;
        const uint32_t channel = (uint32_t)i + 96u;
        const bool enabled = i % 2 == 0;
        const Frame input = {{{delta, channel, enabled, 17u, 100},
                              {7, 31u, true, (uint32_t)i, 200}}, 3};
        const Frame output = shift_frame(input);
        if (output.readings[0].delta != -1 - delta ||
            output.readings[0].channel != (3u * channel + 7u) % 32u ||
            output.readings[0].enabled == enabled ||
            output.readings[0].quality != 17u || output.readings[0].marker != 100 ||
            output.readings[1].delta != 7 || output.readings[1].channel != 31u ||
            !output.readings[1].enabled || output.readings[1].quality != (63u ^ (uint32_t)i) ||
            output.readings[1].marker != 203 || output.count != 3 ||
            input.readings[0].channel != channel % 32u || input.readings[1].marker != 200) return 1;

        const int8_t small = (int8_t)(i - 16);
        const int16_t trim = (int16_t)(i - 2048);
        const uint16_t medium = (uint16_t)(i + 8192);
        const uint64_t large = (uint64_t)i + UINT64_C(35184372088832);
        const int64_t signed_large = (int64_t)i - INT64_C(8796093022208);
        const uint8_t format = (uint8_t)(13 + i % 2);
        const Envelope envelope = {{{format, small, trim, medium, large, signed_large, {i, 37}},
                                    {2, 3, 17, 91, 56, 47, {13, 29}}}, (uint32_t)i};
        const Envelope exchanged = exchange_envelope(envelope);
        const ExtendedBits prior = exchanged.data[0];
        const ExtendedBits latest = exchanged.data[1];
        if (prior.format != 2 || prior.small != 3 || prior.trim != 17 ||
            prior.medium != 91 || prior.large != 56 || prior.signed_large != 47 ||
            prior.offsets[0] != 13 || prior.offsets[1] != 29 ||
            exchanged.epoch != (uint32_t)i + 1u ||
            latest.format != format % 8u || latest.small != small || latest.trim != trim ||
            latest.medium != (uint16_t)i || latest.large != (uint64_t)i ||
            latest.signed_large != signed_large ||
            latest.offsets[0] != i || latest.offsets[1] != 37 ||
            envelope.data[0].format != format % 8u || envelope.data[0].large != (uint64_t)i) return 2;

        const uint8_t flags = (uint8_t)(i + 32);
        const CompactBits compact = {format, flags};
        const CompactBits inverted = invert_flags(compact);
        if (inverted.kind != format % 8u || inverted.flags != (31 ^ i) ||
            compact.flags != flags % 32u) return 3;
    }
    puts("42");
    return 0;
}
