import QtQuick

import qs.services

Chip {
    id: root

    visible: BrightnessService.available

    ChipText {
        icon: true
        accent: true
        text: "󰃟"
    }

    ChipText {
        text: BrightnessService.percent + "%"
    }

    overlay: WheelArea {
        anchors.fill: parent

        onStepped: direction => BrightnessService.adjust(direction * BrightnessService.step)
    }
}
