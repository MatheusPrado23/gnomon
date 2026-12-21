import type { ReactNode } from 'react';

// Inline SVG icons. They are decorative: hidden from assistive technology and
// never focusable, so they do not change the accessible name of the control
// they sit in. Every export of this module is an icon component.

export interface IconProps {
  /** Width and height in px; each icon has its own default. */
  size?: number;
}

function Svg({ size, viewBox = '0 0 24 24', children }: { size: number; viewBox?: string; children: ReactNode }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox={viewBox}
      fill="none"
      stroke="currentColor"
      strokeWidth={1.8}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      {children}
    </svg>
  );
}

/**
 * LogoIcon is the sundial of the app icon (build/appicon.svg) without its
 * green square and hour marks: it sits on the green `.logo` box. The viewBox
 * crops the icon's 64×64 grid around the drawing.
 */
export function LogoIcon({ size = 30 }: IconProps) {
  return (
    <svg width={size} height={size} viewBox="9 12 46 46" stroke="none" aria-hidden="true" focusable="false">
      <rect x="9" y="45" width="46" height="5" rx="2.5" fill="#b9ddd5" />
      <path d="M10 45 A22 22 0 0 1 54 45 Z" fill="#f2f9f7" />
      <path d="M34 45 L29 45 L14.68 35 Z" fill="#135a50" fillOpacity="0.4" />
      <path d="M32 45 L32 20 L44 45 Z" fill="#135a50" />
    </svg>
  );
}

/** PauseCircleIcon marks the idle pause notice. */
export function PauseCircleIcon({ size = 18 }: IconProps) {
  return (
    <Svg size={size}>
      <circle cx="12" cy="12" r="9" />
      <path d="M10 9v6M14 9v6" />
    </Svg>
  );
}

/** PauseIcon goes with the Pausar action. */
export function PauseIcon({ size = 16 }: IconProps) {
  return (
    <Svg size={size}>
      <path d="M9 6v12M15 6v12" />
    </Svg>
  );
}

/** PlayIcon goes with the Retomar action. */
export function PlayIcon({ size = 16 }: IconProps) {
  return (
    <Svg size={size}>
      <path d="M8 5.5v13l10-6.5z" />
    </Svg>
  );
}

/** CheckIcon goes with the Finalizar action. */
export function CheckIcon({ size = 16 }: IconProps) {
  return (
    <Svg size={size}>
      <path d="M5 12.5l4.5 4.5L19 7.5" />
    </Svg>
  );
}

/** CardIcon marks a Jira card in lists. */
export function CardIcon({ size = 18 }: IconProps) {
  return (
    <Svg size={size}>
      <rect x="4" y="5" width="16" height="15" rx="3" />
      <path d="M8 10h8M8 14h5" />
    </Svg>
  );
}

/** ArrowRightIcon goes with links that lead to another view. */
export function ArrowRightIcon({ size = 16 }: IconProps) {
  return (
    <Svg size={size}>
      <path d="M5 12h14M13 6l6 6-6 6" />
    </Svg>
  );
}

/** RefreshIcon goes with "Atualizar". */
export function RefreshIcon({ size = 16 }: IconProps) {
  return (
    <Svg size={size}>
      <path d="M20 11a8 8 0 1 0-2.34 5.66" />
      <path d="M20 4v7h-7" />
    </Svg>
  );
}

const DIAL_RADIUS = 27;
const DIAL_CIRCUMFERENCE = 2 * Math.PI * DIAL_RADIUS;

export interface DialIconProps extends IconProps {
  /** Share of the arc drawn clockwise from the top, from 0 to 1. */
  progress?: number;
}

/**
 * DialIcon is the dial of the timer card: a track, an arc that fills with
 * progress and the clock hands. Its colors come from styles.css.
 */
export function DialIcon({ size = 64, progress = 0 }: DialIconProps) {
  const share = Number.isFinite(progress) ? Math.min(1, Math.max(0, progress)) : 0;
  return (
    <Svg size={size} viewBox="0 0 64 64">
      <circle className="dial-track" cx="32" cy="32" r={DIAL_RADIUS} strokeWidth={4} />
      <circle
        className="dial-arc"
        cx="32"
        cy="32"
        r={DIAL_RADIUS}
        strokeWidth={4}
        strokeDasharray={`${share * DIAL_CIRCUMFERENCE} ${DIAL_CIRCUMFERENCE}`}
        transform="rotate(-90 32 32)"
      />
      <path className="dial-hands" d="M32 20v12l8 5" strokeWidth={2.5} />
    </Svg>
  );
}
