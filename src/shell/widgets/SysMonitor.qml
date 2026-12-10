import qs.services

Chip {
    id: root

    spacing: 12

    Ref {
        service: MetricsService
        module: "cpu"
    }
    Ref {
        service: MetricsService
        module: "memory"
    }
    Ref {
        service: MetricsService
        module: "gpu"
    }

    ChipText {
        icon: true
        accent: true
        text: "󰻠"
    }

    ChipText {
        text: MetricsService.cpuPercent < 0 ? "--" : Math.round(MetricsService.cpuPercent) + "%"
    }

    ChipDivider {
        chip: root
    }

    ChipText {
        icon: true
        accent: true
        text: "󰍛"
    }

    ChipText {
        text: MetricsService.memPercent < 0 ? "--" : Math.round(MetricsService.memPercent) + "%"
    }

    ChipDivider {
        chip: root
    }

    ChipText {
        icon: true
        accent: true
        text: "󰢮"
    }

    ChipText {
        text: MetricsService.gpuPercent < 0 ? "--" : Math.round(MetricsService.gpuPercent) + "%"
    }

    // Integrated GPUs share system RAM and have no VRAM of their own.
    ChipDivider {
        visible: MetricsService.vramPercent >= 0
        chip: root
    }

    ChipText {
        icon: true
        visible: MetricsService.vramPercent >= 0
        accent: true
        text: "󰾲"
    }

    ChipText {
        visible: MetricsService.vramPercent >= 0
        text: Math.round(MetricsService.vramPercent) + "%"
    }
}
