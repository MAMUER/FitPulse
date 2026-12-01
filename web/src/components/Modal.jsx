import { useEffect, useRef } from 'react';

export default function Modal({ label, onClose, className, children }) {
  const dialogRef = useRef(null);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return undefined;

    const onKeyDown = (event) => {
      if (event.key === 'Escape') onClose();
    };

    dialog.addEventListener('keydown', onKeyDown);
    return () => dialog.removeEventListener('keydown', onKeyDown);
  }, [onClose]);

  return (
    <div className={className}>
      <button
        type='button'
        aria-hidden='true'
        tabIndex={-1}
        className='fp-modal-backdrop'
        onClick={onClose}
      />
      <dialog ref={dialogRef} open aria-label={label} className='fp-dialog'>
        {children}
      </dialog>
    </div>
  );
}
