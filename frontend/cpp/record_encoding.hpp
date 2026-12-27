#pragma once
#include "records.hpp"

namespace source_frontend {
bool compact_record(const RecordFields& fields);
RecordFields compact_fields(const std::string& type);
}
