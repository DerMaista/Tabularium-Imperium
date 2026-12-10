import QtQuick
import QtQuick.Layouts

import qs.config

Text {
    id: root

    property bool accent: false

    // Draw the glyph larger while keeping the layout height of a normal text
    // line, so icon labels don't make the chip taller.
    property bool icon: false
    property real iconScale: 1.35

    color: accent ? Colors.accent : Colors.primary
    font.pixelSize: root.icon ? Math.round(Config.fontsize * root.iconScale) : Config.fontsize
    font.family: Config.fontfamily

    verticalAlignment: Text.AlignVCenter
    Layout.preferredHeight: root.icon ? Math.ceil(lineMetrics.height) : -1

    FontMetrics {
        id: lineMetrics

        font.pixelSize: Config.fontsize
        font.family: Config.fontfamily
    }
}
