type IconProps = {
    className?: string;
};

function Svg({ className = 'h-4 w-4', children }: IconProps & { children: React.ReactNode }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.85}
            strokeLinecap="round"
            strokeLinejoin="round"
            className={className}
            aria-hidden="true"
        >
            {children}
        </svg>
    );
}

export function HomeIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="M3 10.5 12 3l9 7.5" />
            <path d="M5 9.5V20a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9.5" />
        </Svg>
    );
}

export function StethoscopeIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="M6 3v5a4 4 0 0 0 8 0V3" />
            <path d="M10 12v3a5 5 0 0 0 10 0v-2" />
            <circle cx="20" cy="11" r="2" />
        </Svg>
    );
}

export function PillIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="m10.5 20.5 10-10a4.95 4.95 0 1 0-7-7l-10 10a4.95 4.95 0 1 0 7 7Z" />
            <path d="m8.5 8.5 7 7" />
        </Svg>
    );
}

export function CardIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <rect x="2.5" y="5" width="19" height="14" rx="2.5" />
            <path d="M2.5 10h19" />
        </Svg>
    );
}

export function PlugIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="M12 22v-5" />
            <path d="M9 8V2" />
            <path d="M15 8V2" />
            <path d="M18 8v5a6 6 0 0 1-12 0V8Z" />
        </Svg>
    );
}

export function SettingsIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <circle cx="12" cy="12" r="3" />
            <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.01a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.01a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
        </Svg>
    );
}

export function ShieldIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z" />
            <path d="m9 12 2 2 4-4" />
        </Svg>
    );
}

export function UserIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <circle cx="12" cy="8" r="4" />
            <path d="M4 21a8 8 0 0 1 16 0" />
        </Svg>
    );
}

export function BuildingIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <rect x="4" y="3" width="16" height="18" rx="2" />
            <path d="M9 8h6M12 5v6M9 15h2M13 15h2M9 18h6" />
        </Svg>
    );
}

export function GridIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <rect x="3" y="3" width="7" height="7" rx="1.5" />
            <rect x="14" y="3" width="7" height="7" rx="1.5" />
            <rect x="3" y="14" width="7" height="7" rx="1.5" />
            <rect x="14" y="14" width="7" height="7" rx="1.5" />
        </Svg>
    );
}

export function SunIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
        </Svg>
    );
}

export function MoonIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z" />
        </Svg>
    );
}

export function PinIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="M12 17v5" />
            <path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16h14v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V6a1 1 0 0 1 1-1h.5V3h-9v2H8a1 1 0 0 1 1 1Z" />
        </Svg>
    );
}

export function CloseIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="M18 6 6 18M6 6l12 12" />
        </Svg>
    );
}

export function BookIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
            <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2Z" />
        </Svg>
    );
}

export function PlayCircleIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <circle cx="12" cy="12" r="9.5" />
            <polygon points="10 8.5 16 12 10 15.5 10 8.5" />
        </Svg>
    );
}

export function PaperclipIcon({ className }: IconProps) {
    return (
        <Svg className={className}>
            <path d="m21.44 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48" />
        </Svg>
    );
}
