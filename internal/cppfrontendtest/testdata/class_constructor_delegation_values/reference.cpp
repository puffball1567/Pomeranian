// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

struct Header {
  const std::string text;

  explicit Header(std::string text) : text(std::move(text)) {}
};

struct Payload {
  std::string message;
  std::array<std::string, 2> parts;
};

static Header header() {
  std::cout << "header default\n";
  return Header("header with its own string allocation");
}

static Payload payload() {
  std::cout << "payload default\n";
  return {"payload with its own string allocation", {"left", "right"}};
}

static std::string label(std::int64_t n) {
  std::cout << "delegated argument\n";
  return n < 0 ? ":negative" : ":nonnegative with allocated storage";
}

struct Packet {
  const Header kind = header();
  Payload data = payload();
  std::vector<std::int64_t> values;
  std::int64_t score;

  explicit Packet(const std::string& text, std::int64_t count = 10)
      : values{count, count + 1}, score(count) {
    std::cout << "packet target\n";
    data.message += text;
    data.parts[1] += text;
  }

  explicit Packet(std::int64_t n) : Packet(label(n)) {
    std::cout << "integer body\n";
    score += n;
    if (n < 0) return;
    data.parts[0] += ":post";
    values = {n, score};
  }

  Packet() : Packet(13) {
    std::cout << "zero parameter body\n";
    data.message += ":zero";
  }
};

static std::int64_t evaluate(std::int64_t n) {
  Packet packet = n == 0 ? Packet{} : Packet{n};
  const auto before = packet;
  packet.data.message += ":after";
  packet.data.parts[1] = "replaced";
  packet.values = {n};
  std::cout << before.kind.text << '\n';
  std::cout << before.data.message << '\n';
  std::cout << before.data.parts[0] << '\n';
  std::cout << before.data.parts[1] << '\n';
  std::cout << packet.data.message << '\n';
  std::cout << packet.data.parts[1] << '\n';
  return before.score + before.values.at(0) + before.values.at(1)
      + static_cast<std::int64_t>(packet.values.size());
}
