import { useApp } from '../contexts/AppContext';

export default function Toast() {
  const { state } = useApp();
  const message = state.__toast;
  if (!message) return null;

  return (
    <output className='fp-toast show' role='status' aria-live='polite'>
      {message}
    </output>
  );
}
