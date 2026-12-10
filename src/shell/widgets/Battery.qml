import Quickshell.Services.UPower

Chip {
    id: root

    readonly property var mainBattery: UPower.displayDevice
    readonly property bool hasBattery: !!root.mainBattery && root.mainBattery.isLaptopBattery

    visible: root.hasBattery
    implicitWidth: root.hasBattery ? root.contentWidth : 0
    implicitHeight: root.hasBattery ? root.contentHeight : 0

    ChipText {
        icon: true
        accent: true
        text: {
            if (!root.mainBattery)
                return "󰁹";
            if (root.mainBattery.state !== UPowerDeviceState.Discharging)
                return "󰂄";
            // battery_10 .. battery_90 are consecutive codepoints; full gets its own.
            const tenth = Math.round(root.mainBattery.percentage * 10);
            if (tenth >= 10)
                return "󰁹";
            return String.fromCodePoint(0xF007A + Math.max(tenth, 1) - 1);
        }
    }

    ChipText {
        text: root.mainBattery ? Math.round(root.mainBattery.percentage * 100) + "%" : "0%"
    }
}
