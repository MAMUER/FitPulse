import { act, render, waitFor } from '@testing-library/react';
import { useRef } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import Captcha, { CAPTCHA_SITE_KEY } from './Captcha';

vi.mock('react', async (importOriginal) => {
  const actual = await importOriginal();
  return { ...actual, useRef: vi.fn(actual.useRef) };
});

const SCRIPT_ID = 'cf-turnstile-script';

function makeTurnstile(overrides = {}) {
  return {
    render: vi.fn(() => 'widget-1'),
    remove: vi.fn(),
    ...overrides,
  };
}

function removeExistingScript() {
  document.getElementById(SCRIPT_ID)?.remove();
}

describe('Captcha', () => {
  beforeEach(() => {
    removeExistingScript();
    delete window.turnstile;
  });

  afterEach(() => {
    vi.restoreAllMocks();
    removeExistingScript();
    delete window.turnstile;
  });

  it('renders a container even though the widget cannot load in jsdom', () => {
    render(<Captcha onToken={vi.fn()} />);
    expect(document.querySelector('.captcha')).toBeInTheDocument();
  });

  it('exports the public site key', () => {
    expect(CAPTCHA_SITE_KEY).toMatch(/^0x/);
  });

  it('renders immediately when turnstile is already on window', async () => {
    window.turnstile = makeTurnstile();
    render(<Captcha onToken={vi.fn()} />);

    await waitFor(() => expect(window.turnstile.render).toHaveBeenCalled());
    expect(window.turnstile.render.mock.calls[0][1]).toMatchObject({
      sitekey: CAPTCHA_SITE_KEY,
      size: 'normal',
    });
  });

  it('forwards the token through the callback', async () => {
    let options;
    window.turnstile = makeTurnstile({
      render: vi.fn((_el, opts) => {
        options = opts;
        return 'widget-1';
      }),
    });
    const onToken = vi.fn();
    render(<Captcha onToken={onToken} />);

    await waitFor(() => expect(options).toBeDefined());
    await act(async () => {
      options.callback('token-value');
    });
    expect(onToken).toHaveBeenCalledWith('token-value');

    await act(async () => {
      options['expired-callback']();
    });
    expect(onToken).toHaveBeenLastCalledWith('');

    await act(async () => {
      options['error-callback']();
    });
    expect(onToken).toHaveBeenLastCalledWith('');
  });

  it('removes the widget on unmount', async () => {
    window.turnstile = makeTurnstile();
    const { unmount } = render(<Captcha onToken={vi.fn()} />);

    await waitFor(() => expect(window.turnstile.render).toHaveBeenCalled());
    unmount();
    expect(window.turnstile.remove).toHaveBeenCalledWith('widget-1');
  });

  it('does not render the widget after unmounting mid-load', async () => {
    window.turnstile = makeTurnstile();
    const { unmount } = render(<Captcha onToken={vi.fn()} />);

    unmount();
    await Promise.resolve();
    expect(window.turnstile.render).not.toHaveBeenCalled();
  });

  it('appends the script tag once and resolves when it loads', async () => {
    const api = makeTurnstile();
    const appended = [];
    vi.spyOn(document.head, 'appendChild').mockImplementation((node) => {
      appended.push(node);
      setTimeout(() => {
        window.turnstile = api;
        node.onload?.();
      }, 0);
      return node;
    });

    render(<Captcha onToken={vi.fn()} />);

    await waitFor(() => expect(api.render).toHaveBeenCalled());
    expect(appended).toHaveLength(1);
    const script = appended[0];
    expect(script.id).toBe(SCRIPT_ID);
    expect(script.src).toContain('challenges.cloudflare.com');
    expect(script.async).toBe(true);
  });

  it('reuses an existing script tag and waits for its load event', async () => {
    const existing = document.createElement('script');
    existing.id = SCRIPT_ID;
    document.head.appendChild(existing);

    const api = makeTurnstile();
    render(<Captcha onToken={vi.fn()} />);

    expect(api.render).not.toHaveBeenCalled();

    window.turnstile = api;
    existing.dispatchEvent(new Event('load'));

    await waitFor(() => expect(api.render).toHaveBeenCalled());
  });

  it('emits an empty token when an existing script fails to load', async () => {
    const existing = document.createElement('script');
    existing.id = SCRIPT_ID;
    document.head.appendChild(existing);

    const onToken = vi.fn();
    render(<Captcha onToken={onToken} />);

    existing.dispatchEvent(new Event('error'));

    await waitFor(() => expect(onToken).toHaveBeenCalledWith(''));
  });

  it('emits an empty token when the script fails to load', async () => {
    vi.spyOn(document.head, 'appendChild').mockImplementation((node) => {
      setTimeout(() => node.onerror?.(), 0);
      return node;
    });

    const onToken = vi.fn();
    render(<Captcha onToken={onToken} />);

    await waitFor(() => expect(onToken).toHaveBeenCalledWith(''));
  });

  it('locks the host size so the embedded iframe cannot be squeezed', () => {
    const { container } = render(<Captcha onToken={vi.fn()} />);
    const host = container.querySelector('.captcha');
    expect(host.style.width).toBe('300px');
    expect(host.style.minWidth).toBe('300px');
    expect(host.style.height).toBe('65px');
    expect(host.style.minHeight).toBe('65px');
    expect(host.style.flex).toBe('0 0 auto');
    expect(host.style.overflow).toBe('visible');
  });

  it('applies a custom class name', () => {
    const { container } = render(
      <Captcha onToken={vi.fn()} className='custom-captcha' />
    );
    const host = container.querySelector('.custom-captcha');
    expect(host).toBeInTheDocument();
    expect(container.querySelector('.captcha')).toBeNull();
    expect(host.style.width).toBe('300px');
    expect(host.style.minWidth).toBe('300px');
  });

  it('returns undefined when the container ref is not attached', () => {
    const mocked = vi.mocked(useRef);
    mocked.mockImplementationOnce((init) => {
      if (init === null) {
        return {
          get current() {
            return null;
          },
          set current(_v) {},
        };
      }
      return { current: init };
    });
    mocked.mockImplementation((init) => ({ current: init }));

    render(<Captcha onToken={vi.fn()} />);
    expect(document.querySelector('.captcha')).toBeInTheDocument();
  });

  it('does not hide after unmount when script load fails', async () => {
    let fail;
    vi.spyOn(document.head, 'appendChild').mockImplementation((node) => {
      fail = () => node.onerror?.();
      return node;
    });

    const onToken = vi.fn();
    const { unmount } = render(<Captcha onToken={onToken} />);
    unmount();
    fail();

    await waitFor(() => expect(onToken).toHaveBeenCalledWith(''));
  });
});
