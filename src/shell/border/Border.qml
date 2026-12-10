// Border.qml
import Quickshell
import Quickshell.Wayland

import qs.services

PanelWindow {
    id: border

    required property int topheight

    property int screenw: screen.width
    property int screenh: screen.height
    property real uniformMargin: Math.max(Math.min(screenw, screenh) * 0.01, 15 )
    property real strokeWidth: uniformMargin / 6

    // Snapped, the exclusive zone ends exactly at the chips' bottom edge.
    implicitHeight: SnapService.snapped ? topheight : topheight + uniformMargin / 2


    anchors {
        left: true
        right: true
        top: true
    }


    WlrLayershell.layer: WlrLayer.Bottom
    mask: Region {}


    color: "transparent"
}