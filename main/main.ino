#include <DFRobotDFPlayerMini.h>

HardwareSerial mySerial(2);
DFRobotDFPlayerMini player;

bool playing;
bool paused;
int vol = 15;
int songIDX = 1;

void setup() {
  Serial.begin(115200);

  // RX, TX (ESP32 side)
  mySerial.begin(9600, SERIAL_8N1, 26, 27);

  Serial.println("Starting DFPlayer...");

  if (!player.begin(mySerial)) {
    Serial.println("DFPlayer not found!");
    while (true);
  }

  Serial.println("DFPlayer ready!");

  player.volume(vol);
}

void loop() {
  if (!Serial.available()) {
    return;
  }

  String cmd = Serial.readStringUntil('\n');
  cmd.trim();

  String arg;

  int spaceIndex = cmd.indexOf(' ');
  if (spaceIndex > 0) {
    arg = cmd.substring(spaceIndex + 1);
    arg.trim();
    cmd = cmd.substring(0, spaceIndex);
  }

  Serial.print("GOT: ");
  Serial.println(cmd);

  if (cmd == "play") {
    playing = true;
    paused = false;
    player.play(songIDX);

  } else if (cmd == "pause") {
    if (playing && !paused) {
      paused = true;
      player.pause();
    }

  } else if (cmd == "resume") {
    if (playing && paused) {
      paused = false;
      player.start();
    }

  } else if (cmd == "stop") {
    playing = false;
    paused = false;
    player.stop();

  } else if (cmd == "next") {
    songIDX++;

    if (playing) {
      paused = false;
      player.play(songIDX);
    }

  } else if (cmd == "prev") {
    if (songIDX > 1) {
      songIDX--;
    }

    if (playing) {
      paused = false;
      player.play(songIDX);
    }

  } else if (cmd == "vol") {
    vol = arg.toInt();

    if (vol < 0) vol = 0;
    if (vol > 30) vol = 30;

    player.volume(vol);
  }
}
