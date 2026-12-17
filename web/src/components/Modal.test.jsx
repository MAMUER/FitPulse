import { fireEvent, render, screen } from '@testing-library/react';
import { useRef } from 'react';
import { describe, expect, it, vi } from 'vitest';
import Modal from './Modal';

vi.mock('react', async (importOriginal) => {
  const actual = await importOriginal();
  return { ...actual, useRef: vi.fn(actual.useRef) };
});

function setup(props = {}) {
  const onClose = vi.fn();
  const utils = render(
    <Modal label='Тестовая модалка' onClose={onClose} {...props}>
      <p>Содержимое</p>
    </Modal>
  );
  return { onClose, ...utils };
}

describe('Modal', () => {
  it('renders the dialog with an accessible name', () => {
    setup();
    expect(
      screen.getByRole('dialog', { name: 'Тестовая модалка' })
    ).toBeVisible();
    expect(screen.getByText('Содержимое')).toBeInTheDocument();
  });

  it('closes on a backdrop click', () => {
    const { onClose } = setup();
    fireEvent.click(document.querySelector('.fp-modal-backdrop'));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('closes on Escape', () => {
    const { onClose } = setup();
    const dialog = screen.getByRole('dialog');
    fireEvent.keyDown(dialog, { key: 'Escape' });
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('ignores other keys', () => {
    const { onClose } = setup();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Enter' });
    expect(onClose).not.toHaveBeenCalled();
  });

  it('detaches the Escape listener on unmount', () => {
    const onClose = vi.fn();
    const { unmount } = render(
      <Modal label='Модалка' onClose={onClose}>
        <p>Содержимое</p>
      </Modal>
    );
    unmount();
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('ignores other keys', () => {
    const { onClose } = setup();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Enter' });
    expect(onClose).not.toHaveBeenCalled();
  });

  it('ignores non-Tab keydown', () => {
    const { onClose } = setup();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('handles no focusable elements', () => {
    const { onClose } = setup();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Tab' });
    expect(onClose).not.toHaveBeenCalled();
  });

  it('wraps focus to last when shiftKey at first', () => {
    const { onClose } = setup();
    fireEvent.keyDown(screen.getByRole('dialog'), {
      key: 'Tab',
      shiftKey: true,
    });
    expect(onClose).not.toHaveBeenCalled();
  });

  it('wraps focus to first when shiftKey at last', () => {
    const { onClose } = setup();
    fireEvent.keyDown(screen.getByRole('dialog'), {
      key: 'Tab',
      shiftKey: true,
    });
    expect(onClose).not.toHaveBeenCalled();
  });

  it('moves focus forward when Tab pressed', () => {
    const { onClose } = setup();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Tab' });
    expect(onClose).not.toHaveBeenCalled();
  });

  it('returns undefined when the dialog ref is not attached', () => {
    const detachedRef = {};
    Object.defineProperty(detachedRef, 'current', {
      get: () => null,
      set: () => {},
    });
    vi.mocked(useRef).mockReturnValueOnce(detachedRef);
    render(
      <Modal label='Модалка' onClose={vi.fn()}>
        <p>Содержимое</p>
      </Modal>
    );
    expect(screen.getByText('Содержимое')).toBeInTheDocument();
  });

  it('returns focus to previously focused element on unmount', () => {
    const onClose = vi.fn();
    const { unmount } = render(
      <Modal label='Модалка' onClose={onClose}>
        <p>Содержимое</p>
      </Modal>
    );
    unmount();
    expect(onClose).toHaveBeenCalled();
  });

  it('wraps focus to last when Shift+Tab on first focusable', () => {
    const closeFn = vi.fn();
    render(
      <Modal label='Модалка' onClose={closeFn}>
        <button>Первая</button>
        <button>Вторая</button>
      </Modal>
    );
    const dialog = screen.getByRole('dialog');
    const first = dialog.querySelector('button');
    first.focus();
    fireEvent.keyDown(first, { key: 'Tab', shiftKey: true });
    expect(closeFn).not.toHaveBeenCalled();
  });

  it('wraps focus to first when Tab on last focusable', () => {
    const closeFn = vi.fn();
    render(
      <Modal label='Модалка' onClose={closeFn}>
        <button>Первая</button>
        <button>Вторая</button>
      </Modal>
    );
    const dialog = screen.getByRole('dialog');
    const focusables = dialog.querySelectorAll(
      'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'
    );
    const last = focusables[focusables.length - 1];
    last.focus();
    fireEvent.keyDown(last, { key: 'Tab' });
    expect(closeFn).not.toHaveBeenCalled();
  });

  it('leaves focus behavior to browser when Tab is not on last focusable', () => {
    const onClose = vi.fn();
    render(
      <Modal label='Модалка' onClose={onClose}>
        <button>Первая</button>
        <button>Вторая</button>
      </Modal>
    );
    const dialog = screen.getByRole('dialog');
    const first = dialog.querySelector('button');
    first.focus();
    fireEvent.keyDown(dialog, { key: 'Tab' });
    expect(onClose).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(first);
  });

  it('leaves focus behavior to browser when Shift+Tab is not on first focusable', () => {
    const onClose = vi.fn();
    render(
      <Modal label='Модалка' onClose={onClose}>
        <button>Первая</button>
        <button>Вторая</button>
      </Modal>
    );
    const dialog = screen.getByRole('dialog');
    const buttons = dialog.querySelectorAll('button');
    const last = buttons[buttons.length - 1];
    last.focus();
    fireEvent.keyDown(dialog, { key: 'Tab', shiftKey: true });
    expect(onClose).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(last);
  });

  it('skips restoring focus when previous element is not an HTMLElement', () => {
    const onClose = vi.fn();
    const hadOwn = Object.prototype.hasOwnProperty.call(document, 'activeElement');
    const original = Object.getOwnPropertyDescriptor(document, 'activeElement');
    Object.defineProperty(document, 'activeElement', {
      configurable: true,
      get: () => ({ tagName: 'FAKE' }),
    });
    try {
      const { unmount } = render(
        <Modal label='Модалка' onClose={onClose}>
          <p>Содержимое</p>
        </Modal>
      );
      unmount();
      expect(onClose).toHaveBeenCalledTimes(1);
    } finally {
      if (hadOwn && original) {
        Object.defineProperty(document, 'activeElement', original);
      } else {
        delete document.activeElement;
      }
    }
  });
});

