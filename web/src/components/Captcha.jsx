import { useEffect, useRef, useState } from 'react';

export const CAPTCHA_SITE_KEY =
  import.meta.env.VITE_CAPTCHA_SITE_KEY || '0x4AAAAAAFAyPN_m3SG9U_kR';

const SCRIPT_ID = 'cf-turnstile-script';
const SCRIPT_SRC =
  'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit';

// The iframe's max-width:100% is resolved against this host. Locking the host
// width/min-width keeps the 300x65 widget from being squeezed by flex parents.
const TURNSTILE_HOST_STYLE = {
  width: '300px',
  minWidth: '300px',
  maxWidth: 'none',
  height: '65px',
  minHeight: '65px',
  flex: '0 0 auto',
  overflow: 'visible',
};

function loadTurnstile() {
  if (window.turnstile) {
    return Promise.resolve(window.turnstile);
  }

  const existing = document.getElementById(SCRIPT_ID);
  if (existing) {
    return new Promise((resolve, reject) => {
      const onError = () => reject(new Error('turnstile failed to load'));
      existing.addEventListener('load', () => resolve(window.turnstile), {
        once: true,
      });
      existing.addEventListener('error', onError, { once: true });
    });
  }

  return new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.id = SCRIPT_ID;
    script.src = SCRIPT_SRC;
    script.async = true;
    script.onload = () => resolve(window.turnstile);
    script.onerror = () => reject(new Error('turnstile failed to load'));
    document.head.appendChild(script);
  });
}

export default function Captcha({ onToken, className = 'captcha' }) {
  const containerRef = useRef(null);
  const onTokenRef = useRef(onToken);
  const [hidden, setHidden] = useState(false);
  onTokenRef.current = onToken;

  useEffect(() => {
    const container = containerRef.current;
    if (!container) {
      return undefined;
    }
    let widgetId = null;
    let cancelled = false;
    const emit = (token) => onTokenRef.current?.(token || '');
    const hide = () => {
      if (!cancelled) setHidden(true);
    };

    loadTurnstile()
      .then((turnstile) => {
        if (cancelled || !container.isConnected) {
          return;
        }
        widgetId = turnstile.render(container, {
          sitekey: CAPTCHA_SITE_KEY,
          size: 'normal',
          callback: (token) => {
            if (!cancelled) emit(token);
          },
          'expired-callback': () => {
            if (!cancelled) emit('');
          },
          'error-callback': () => {
            if (cancelled) return;
            emit('');
            hide();
          },
        });
        if (cancelled && widgetId && window.turnstile?.remove) {
          window.turnstile.remove(widgetId);
          widgetId = null;
        }
      })
      .catch(() => {
        if (cancelled) return;
        emit('');
        hide();
      });

    return () => {
      cancelled = true;
      emit('');
      if (widgetId && window.turnstile?.remove) {
        window.turnstile.remove(widgetId);
      }
    };
  }, []);

  return (
    <div
      ref={containerRef}
      className={className}
      style={
        hidden
          ? { ...TURNSTILE_HOST_STYLE, display: 'none' }
          : TURNSTILE_HOST_STYLE
      }
    />
  );
}
