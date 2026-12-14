import { useEffect, useRef, useState } from 'react';

type Props = {
    onChange: (dataUrl: string) => void;
    height?: number;
};

export default function SignaturePad({ onChange, height = 140 }: Props) {
    const canvasRef = useRef<HTMLCanvasElement | null>(null);
    const drawingRef = useRef(false);
    const [hasStroke, setHasStroke] = useState(false);

    useEffect(() => {
        const canvas = canvasRef.current;
        if (!canvas) return;
        const ctx = canvas.getContext('2d');
        if (!ctx) return;
        ctx.fillStyle = '#ffffff';
        ctx.fillRect(0, 0, canvas.width, canvas.height);
        ctx.strokeStyle = '#0f172a';
        ctx.lineWidth = 2.2;
        ctx.lineCap = 'round';
        ctx.lineJoin = 'round';
    }, []);

    const getPoint = (e: React.PointerEvent<HTMLCanvasElement>) => {
        const canvas = canvasRef.current!;
        const rect = canvas.getBoundingClientRect();
        const scaleX = canvas.width / rect.width;
        const scaleY = canvas.height / rect.height;
        return {
            x: (e.clientX - rect.left) * scaleX,
            y: (e.clientY - rect.top) * scaleY,
        };
    };

    const handlePointerDown = (e: React.PointerEvent<HTMLCanvasElement>) => {
        const canvas = canvasRef.current;
        if (!canvas) return;
        canvas.setPointerCapture(e.pointerId);
        const ctx = canvas.getContext('2d');
        if (!ctx) return;
        const pt = getPoint(e);
        drawingRef.current = true;
        ctx.beginPath();
        ctx.moveTo(pt.x, pt.y);
    };

    const handlePointerMove = (e: React.PointerEvent<HTMLCanvasElement>) => {
        if (!drawingRef.current) return;
        const canvas = canvasRef.current;
        if (!canvas) return;
        const ctx = canvas.getContext('2d');
        if (!ctx) return;
        const pt = getPoint(e);
        ctx.lineTo(pt.x, pt.y);
        ctx.stroke();
        if (!hasStroke) setHasStroke(true);
    };

    const handlePointerUp = () => {
        if (!drawingRef.current) return;
        drawingRef.current = false;
        const canvas = canvasRef.current;
        if (canvas && hasStroke) {
            onChange(canvas.toDataURL('image/png'));
        }
    };

    const clear = () => {
        const canvas = canvasRef.current;
        if (!canvas) return;
        const ctx = canvas.getContext('2d');
        if (!ctx) return;
        ctx.fillStyle = '#ffffff';
        ctx.fillRect(0, 0, canvas.width, canvas.height);
        setHasStroke(false);
        onChange('');
    };

    return (
        <div className="space-y-1.5">
            <div className="overflow-hidden rounded-xl border border-dashed border-slate-300 bg-white">
                <canvas
                    ref={canvasRef}
                    width={520}
                    height={height}
                    onPointerDown={handlePointerDown}
                    onPointerMove={handlePointerMove}
                    onPointerUp={handlePointerUp}
                    onPointerCancel={handlePointerUp}
                    className="w-full touch-none cursor-crosshair"
                />
            </div>
            <div className="flex items-center justify-between text-[11px] text-slate-500">
                <span>Firma autógrafa digitalizada (táctil o mouse)</span>
                <button
                    type="button"
                    onClick={clear}
                    className="font-semibold text-slate-600 hover:text-slate-900"
                >
                    Limpiar firma
                </button>
            </div>
        </div>
    );
}
