import { useEffect, useRef } from 'react';

export default function Modal({ label, onClose, className, children }) {
  const dialogRef = useRef(null);
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return undefined;

    const previouslyFocused = document.activeElement;
    dialog.focus();

    const focusableSelector =
      'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])';

    const onKeyDown = (event) => {
      if (event.key === 'Escape') {
        onCloseRef.current();
        return;
      }
      if (event.key !== 'Tab') return;
      const focusable = dialog.querySelectorAll(focusableSelector);
      if (focusable.length === 0) {
        event.preventDefault();
        return;
      }
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    };

    dialog.addEventListener('keydown', onKeyDown);
    return () => {
      dialog.removeEventListener('keydown', onKeyDown);
      if (previouslyFocused instanceof HTMLElement) {
        previouslyFocused.focus();
      }
      onCloseRef.current();
    };
  }, []);

  return (
      <div className={className}>
        <button
          type='button'
          tabIndex={-1}
          className='fp-modal-backdrop'
          onClick={onClose}
        />
      <dialog
        ref={dialogRef}
        open
        tabIndex={-1}
        aria-modal='true'
        aria-label={label}
        className='fp-dialog'
      >
        {children}
      </dialog>
    </div>
  );
}
