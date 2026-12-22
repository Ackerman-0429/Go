// Use local catalog photography for the original seeded demo-image addresses.
// Custom product image URLs are returned unchanged.
const demoImages = Object.freeze({
  phone1: 'phone1', phone1b: 'phone1', phone2: 'phone2',
  laptop1: 'laptop1', laptop1b: 'laptop1', laptop2: 'laptop2',
  shirt1: 'shirt1', jacket1: 'jacket1', charger: 'charger', offline: 'offline'
});

function productImage(value) {
  if (typeof value !== 'string') return '';
  const demo = value.match(/^https:\/\/picsum\.photos\/seed\/([a-z0-9]+)\/\d+\/\d+$/);
  if (demo && Object.hasOwn(demoImages, demo[1])) {
    return '/assets/products/' + demoImages[demo[1]] + '.webp';
  }
  return value;
}
