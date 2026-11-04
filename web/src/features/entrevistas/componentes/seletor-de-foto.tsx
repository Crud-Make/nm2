import { useRef } from "react";

export function SeletorDeFoto(p: {
  previa: string | undefined;
  erro: string | undefined;
  aoEscolher: (arquivo: File | undefined) => void;
}) {
  const ref = useRef<HTMLInputElement>(null);
  const abrir = () => ref.current?.click();
  return (
    <div className="space-y-2">
      <p className="text-sm font-medium">Foto com nome e assinatura</p>
      <p className="text-xs text-muted-foreground">
        Tire uma foto ou envie uma imagem com o nome escrito à mão e a assinatura. JPEG, PNG ou
        HEIC, até 8 MB.
      </p>
      <input
        ref={ref}
        type="file"
        accept="image/jpeg,image/png,image/heic,image/heif,.jpg,.jpeg,.png,.heic,.heif"
        capture="environment"
        className="sr-only"
        aria-label="Foto com nome e assinatura"
        onChange={(evento) => p.aoEscolher(evento.target.files?.[0])}
      />
      <Previa previa={p.previa} aoAbrir={abrir} />
      {p.erro !== undefined && (
        <p role="alert" className="text-xs text-destructive">
          {p.erro}
        </p>
      )}
    </div>
  );
}

function Previa({ previa, aoAbrir }: { previa: string | undefined; aoAbrir: () => void }) {
  if (previa === undefined) {
    return (
      <button
        type="button"
        onClick={aoAbrir}
        className="flex h-48 w-full items-center justify-center rounded-lg border border-dashed text-sm text-muted-foreground"
      >
        Clique para tirar a foto ou enviar
      </button>
    );
  }
  return (
    <button type="button" className="block w-full" onClick={aoAbrir}>
      <img src={previa} alt="Prévia da foto" className="h-48 w-full rounded-lg object-cover" />
    </button>
  );
}
