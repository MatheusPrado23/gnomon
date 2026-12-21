import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import * as Icons from './Icons';
import { LogoIcon } from './Icons';

describe('Icons', () => {
  it('os ícones são decorativos e não mudam o nome acessível', () => {
    render(
      <button type="button">
        <LogoIcon /> Pausar
      </button>,
    );

    expect(screen.getByRole('button', { name: 'Pausar' })).toBeInTheDocument();

    const icons = Object.entries(Icons);
    expect(icons.length).toBeGreaterThanOrEqual(2);
    for (const [name, Icon] of icons) {
      const { container, unmount } = render(<Icon />);

      const svg = container.querySelector('svg');
      expect(svg, name).not.toBeNull();
      expect(svg, name).toHaveAttribute('aria-hidden', 'true');
      expect(svg, name).toHaveAttribute('focusable', 'false');
      expect(svg?.querySelector('title'), name).toBeNull();
      unmount();
    }
  });

  it('o tamanho do ícone vem da prop', () => {
    const { container } = render(<LogoIcon size={40} />);

    const svg = container.querySelector('svg');
    expect(svg).toHaveAttribute('width', '40');
    expect(svg).toHaveAttribute('height', '40');
  });
});
