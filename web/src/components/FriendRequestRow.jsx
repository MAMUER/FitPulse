import React from 'react';

export default function FriendRequestRow({ req, t, onRespond }) {
  return (
    <div className='body-row'>
      <span>
        <b>{req.display_name || t('Участник', 'Member')}</b>
      </span>
      <div className='row-buttons'>
        <button
          type='button'
          className='secondary'
          onClick={() => onRespond(req.id, 'accept')}
        >
          {t('Принять', 'Accept')}
        </button>
        <button
          type='button'
          className='danger'
          onClick={() => onRespond(req.id, 'decline')}
        >
          {t('Отклонить', 'Decline')}
        </button>
      </div>
    </div>
  );
}