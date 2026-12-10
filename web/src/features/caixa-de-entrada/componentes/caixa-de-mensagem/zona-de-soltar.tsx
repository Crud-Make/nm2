import { useRef, useState, type DragEvent, type ReactNode } from "react";

interface Props {
  ativa: boolean;
  aoSoltar: (arquivo: File) => void;
  children: ReactNode;
}

const temArquivo = (evento: DragEvent) =>
  evento.dataTransfer.types.includes("Files");

// arrastar o arquivo para qualquer ponto da conversa (spec 005, cenário 4); só com a caixa liberada
export function ZonaDeSoltar({ ativa, aoSoltar, children }: Props) {
  const [sobre, setSobre] = useState(false);
  // dragenter/dragleave disparam a cada filho; o contador diz quando o arquivo saiu de fato
  const profundidade = useRef(0);
  const sair = () => {
    profundidade.current = 0;
    setSobre(false);
  };
  if (!ativa)
    return (
      <div className="relative flex min-h-0 flex-1 flex-col">{children}</div>
    );
  return (
    <div
      className="relative flex min-h-0 flex-1 flex-col"
      onDragEnter={(evento) => {
        if (!temArquivo(evento)) return;
        profundidade.current += 1;
        setSobre(true);
      }}
      onDragLeave={() => {
        profundidade.current -= 1;
        if (profundidade.current <= 0) sair();
      }}
      onDragOver={(evento) => {
        if (temArquivo(evento)) evento.preventDefault();
      }}
      onDrop={(evento) => {
        evento.preventDefault();
        sair();
        const arquivo = evento.dataTransfer.files[0];
        if (arquivo !== undefined) aoSoltar(arquivo);
      }}
    >
      {children}
      {sobre && (
        <div className="pointer-events-none absolute inset-2 z-20 grid place-items-center rounded-2xl border-2 border-dashed border-canal-acento bg-card/85 text-sm font-medium text-foreground">
          Solte o arquivo para enviar
        </div>
      )}
    </div>
  );
}
