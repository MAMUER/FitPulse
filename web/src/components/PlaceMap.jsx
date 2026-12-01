import { useApp } from '../contexts/AppContext';

const PLACES = [
  { name: 'Дом', icon: 'fa-house' },
  { name: 'Работа', icon: 'fa-building' },
  { name: 'Бассейн', icon: 'fa-person-swimming' },
  { name: 'Зал', icon: 'fa-dumbbell' },
  { name: 'Учеба', icon: 'fa-graduation-cap' },
];

export default function PlaceMap() {
  const { state, selectPlace } = useApp();
  const selected = state.selectedPlace || 'Дом';

  return (
    <div className='place-buttons'>
      {PLACES.map((place) => (
        <button
          type='button'
          key={place.name}
          className={`place-button ${selected === place.name ? 'active' : ''}`}
          onClick={() => selectPlace(place.name)}
        >
          <i className={`fas ${place.icon}`} /> {place.name}
        </button>
      ))}
    </div>
  );
}
