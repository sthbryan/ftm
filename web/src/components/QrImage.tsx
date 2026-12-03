import QRCode from 'qrcode';
import { useEffect, useRef, useState } from 'preact/hooks';

/** Renders a QR for a URL with a white quiet zone, sized in CSS pixels. */
export function QrImage({
  value,
  size = 220,
  class: className,
  alt,
}: {
  value: string;
  size?: number;
  class?: string;
  alt?: string;
}) {
  const [dataUrl, setDataUrl] = useState('');
  const imgRef = useRef<HTMLImageElement>(null);

  useEffect(() => {
    if (!value) return;
    let active = true;

    QRCode.toDataURL(value, {
      width: Math.max(240, size * 3),
      margin: 1,
      color: { dark: '#000000', light: '#ffffff' },
    })
      .then((next) => {
        if (active) setDataUrl(next);
      })
      .catch(() => undefined);

    return () => {
      active = false;
    };
  }, [value, size]);

  // Publish the rendered width as --qr-size on the viewfinder frame so its
  // scan chrome scales with the frame instead of a fixed size.
  useEffect(() => {
    const img = imgRef.current;
    const frame = img?.parentElement;
    if (!img || !frame) return;

    const sync = () => {
      const width = img.getBoundingClientRect().width;
      if (width > 0) frame.style.setProperty('--qr-size', `${Math.round(width)}px`);
    };

    // Measure now (a forced layout gives the real width before paint) and keep
    // the frame in step if the panel is resized later.
    sync();
    const observer = new ResizeObserver(sync);
    observer.observe(img);

    return () => observer.disconnect();
  }, [dataUrl]);

  if (!dataUrl) {
    return <span class="sph-spinner sph-spinner--md" />;
  }

  return (
    <img
      ref={imgRef}
      src={dataUrl}
      alt={alt ?? value}
      width={size}
      height={size}
      class={className}
      style={{ width: `${size}px`, height: `${size}px` }}
    />
  );
}
