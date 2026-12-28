import { useMemo } from 'preact/hooks';
import QRCode from 'qrcode';

/** The link as a QR drawn in the theme's own ink, dark on light in every theme. */
export function QrCode({ value }: { value: string }) {
  const { size, d } = useMemo(() => {
    const { data, size: side } = QRCode.create(value, { errorCorrectionLevel: 'M' }).modules;
    let path = '';
    for (let y = 0; y < side; y += 1) {
      for (let x = 0; x < side; x += 1) {
        const start = x;
        while (x < side && data[y * side + x]) x += 1;
        if (x > start) path += `M${start} ${y}h${x - start}v1h${start - x}z`;
      }
    }
    return { size: side, d: path };
  }, [value]);

  return (
    <svg class="ftm-code" viewBox={`0 0 ${size} ${size}`} shape-rendering="crispEdges" aria-hidden="true">
      <path d={d} />
    </svg>
  );
}
