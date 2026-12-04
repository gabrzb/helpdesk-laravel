const paths = {
    paperclip:
        'M21 11.5 12.3 20.2a5.5 5.5 0 0 1-7.8-7.8l8.5-8.5a3.7 3.7 0 0 1 5.2 5.2l-8.5 8.5a1.8 1.8 0 0 1-2.6-2.6l7.8-7.8',
    plus: 'M12 5v14M5 12h14',
    arrowLeft: 'M19 12H5m6-6-6 6 6 6',
    check: 'M5 12.5 10 17 19 7',
    user: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8Zm-7 8a7 7 0 0 1 14 0',
    inbox: 'M3 13h5l2 3h4l2-3h5M5 5h14l2 8v6H3v-6l2-8Z',
};

export function Icon({ name, className = 'size-4' }: { name: keyof typeof paths; className?: string }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.8}
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden
            className={className}
        >
            <path d={paths[name]} />
        </svg>
    );
}
