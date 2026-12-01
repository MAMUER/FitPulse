const PATH_SEGMENT = /^[A-Za-z0-9][A-Za-z0-9._~-]{0,127}$/;

export function isValidPathSegment(value) {
  return PATH_SEGMENT.test(String(value ?? ''));
}

export function pathSegment(value) {
  if (!isValidPathSegment(value)) {
    throw new Error('Invalid path parameter');
  }
  return encodeURIComponent(String(value));
}
