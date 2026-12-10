pragma ComponentBehavior: Bound

import QtQuick
import Quickshell.Services.SystemTray

import qs.config
import qs.services
import qs.tray

Chip {
    id: root

    readonly property bool populated: TrayService.count > 0

    // The chip is laid out as one text line tall (lineHeight), so it matches
    // the text chips; the icons fill that whole line and their highlight cells
    // spill into the chip padding. Whole pixels with even padding, so the
    // centered icon never gets rounded off center.
    readonly property real lineHeight: Math.ceil(metrics.height)
    readonly property real iconSize: root.lineHeight
    readonly property real iconPadding: Math.round(root.strokeWidth)
    readonly property real cellSize: root.iconSize + root.iconPadding * 2

    FontMetrics {
        id: metrics

        font.pixelSize: Config.fontsize
        font.family: Config.fontfamily
    }

    visible: root.populated
    implicitWidth: root.populated ? root.contentWidth : 0
    implicitHeight: root.populated ? root.contentHeight : 0

    Item {
        implicitWidth: row.implicitWidth
        implicitHeight: root.lineHeight

        Row {
            id: row

            anchors.verticalCenter: parent.verticalCenter
            spacing: root.uniformMargin / 2

            Repeater {
                model: TrayService.items

                delegate: Rectangle {
                    id: entry

                    required property SystemTrayItem modelData

                    readonly property bool attention: entry.modelData.status === Status.NeedsAttention

                    readonly property bool menuOpen: TrayService.menuItem === entry.modelData

                    anchors.verticalCenter: parent.verticalCenter

                    width: root.cellSize
                    height: root.cellSize

                    color: entry.menuOpen || entry.attention ? Colors.accent : "transparent"

                    TrayIcon {
                        anchors.centerIn: parent

                        size: root.iconSize
                        source: entry.modelData.icon
                        tint: entry.menuOpen || entry.attention ? Colors.background : Colors.primary
                        shade: entry.color.a > 0 ? entry.color : Colors.background
                    }

                    function anchorMenu() {
                        const point = entry.mapToItem(null, entry.width / 2, entry.height);
                        TrayService.toggleMenu(entry.modelData, root.screen.name, point.x, point.y);
                    }

                    MouseArea {
                        anchors.fill: parent
                        acceptedButtons: Qt.LeftButton | Qt.MiddleButton | Qt.RightButton

                        onClicked: mouse => {
                            if (mouse.button === Qt.RightButton) {
                                entry.anchorMenu();
                                return;
                            }

                            if (mouse.button === Qt.MiddleButton) {
                                entry.modelData.secondaryActivate();
                                return;
                            }

                            if (entry.modelData.onlyMenu) {
                                entry.anchorMenu();
                                return;
                            }

                            entry.modelData.activate();
                        }

                        onWheel: wheel => {
                            if (wheel.angleDelta.y !== 0)
                                entry.modelData.scroll(wheel.angleDelta.y, false);
                            if (wheel.angleDelta.x !== 0)
                                entry.modelData.scroll(wheel.angleDelta.x, true);
                        }
                    }
                }
            }
        }
    }
}
