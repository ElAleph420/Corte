// Portadas vectoriales originales. El dibujo se adapta al formato de cada tarjeta.
const colors = ['#c2fb73', '#b89afa', '#ff9368'];
const range = (n, fn) => Array.from({ length: n }, (_, i) => fn(i)).join('');
let seq = 0;
function art(k) {
  const id = 'a' + ++seq,
    c = colors[k],
    bg = ['#182416', '#221c38', '#351e20'][k];
  let base = '<rect width="600" height="260" fill="' + bg + '"/>';
  let graphic;
  if (k === 0) {
    graphic = range(72, (i) => {
      const t = i / 72;
      const pts = range(106, (j) => {
        const x = j * 6 - 12,
          v = x / 600;
        const y =
          131 +
          (t - 0.5) * 68 +
          Math.sin(v * 9 + t * 2.7 + 0.3) * (48 + 38 * Math.cos(v * 5.7 + t)) +
          Math.sin(v * 15 - t * 3 + 1) * 32;
        return x + ',' + y.toFixed(1) + ' ';
      });
      return (
        '<polyline points="' +
        pts +
        '" fill="none" stroke="' +
        c +
        '" stroke-width="1.25" opacity="' +
        (0.44 + t * 0.52) +
        '"/>'
      );
    });
  } else if (k === 1) {
    const sun =
      '<defs><linearGradient id="' +
      id +
      '" x2="0" y2="1"><stop stop-color="#ead3ff"/><stop offset="1" stop-color="#8f55ee"/></linearGradient></defs><circle cx="345" cy="133" r="95" fill="url(#' +
      id +
      ')"/>' +
      range(
        10,
        (i) =>
          '<rect x="239" width="211" y="' +
          (95 + i * 12) +
          '" height="' +
          (1 + i * 0.7) +
          '" fill="' +
          bg +
          '"/>',
      );
    graphic =
      range(
        55,
        (i) =>
          '<circle cx="' +
          ((i * 71) % 600) +
          '" cy="' +
          ((i * i * 31) % 157) +
          '" r="' +
          ((i % 4) * 0.32 + 0.35) +
          '" fill="#edd6ff" opacity=".6"/>',
      ) +
      sun +
      range(26, (i) => {
        const pts = range(61, (j) => {
          const x = j * 10;
          const y =
            189 +
            i * 4 -
            (0.7 +
              0.28 * Math.sin(j / 6 + i / 13) +
              0.17 * Math.cos(j / 2 + i / 4) +
              0.04 * Math.sin(j * 23)) *
              Math.min(160, Math.abs(x - 345) * 0.65) *
              (1 - i / 31);
          return x + ',' + y.toFixed(1) + ' ';
        });
        return (
          '<polygon points="0,300 ' + pts + '600,300" fill="#211935" stroke="#ae87ff" stroke-width="1"/>'
        );
      });
  } else {
    graphic =
      '<g transform="translate(300 130) rotate(-23)">' +
      range(44, (i) => {
        const t = i / 43;
        return (
          '<rect x="' +
          (t * 330 - 285) +
          '" y="' +
          (-118 + 38 * Math.cos(t * 6)) +
          '" width="216" height="208" rx="49" fill="#321b21" stroke="' +
          c +
          '" stroke-width="' +
          (2.5 - t * 1.6) +
          '" opacity=".94" transform="rotate(' +
          (26 * t - 12) +
          ')"/>'
        );
      }) +
      '<path d="M117 -38Q116 -53 132 -45L194 -8Q210 1 194 11L132 47Q117 55 117 39Z" fill="' +
      c +
      '" transform="translate(-2 -9) rotate(14)"/></g>';
  }
  return (
    '<svg class="art" viewBox="0 0 600 260" preserveAspectRatio="xMidYMid slice" aria-hidden="true">' +
    base +
    graphic +
    '</svg>'
  );
}
