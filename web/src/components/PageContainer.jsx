import { useApp } from '../contexts/AppContext';

export default function PageContainer({ children, onBack }) {
  const { t, go } = useApp();

  return (
    <section className='page-container'>
      {children}
      <button
        type='button'
        className='btn-back'
        onClick={() => (onBack ? onBack() : go('home'))}
      >
        <i className='fas fa-arrow-left' /> {t('Назад', 'Back')}
      </button>
    </section>
  );
}
