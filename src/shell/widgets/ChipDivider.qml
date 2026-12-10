import QtQuick
import QtQuick.Layouts

import qs.config

// A vertical stroke that splits a chip into segments, drawn like the chip's
// border and spanning its full height (without making the chip any taller).
Item {
    id: root

    required property Item chip

    implicitWidth: root.chip.strokeWidth
    implicitHeight: 0
    Layout.fillHeight: true

    Rectangle {
        anchors.centerIn: parent

        width: root.chip.strokeWidth
        height: root.chip.height
        color: Colors.accent
    }
}
