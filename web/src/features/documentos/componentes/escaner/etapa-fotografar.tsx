import { Button } from "@/ui/button";

interface Props {
  celular: boolean;
  carregando: boolean;
  aoAbrirCamera: () => void;
  aoAbrirGaleria: () => void;
}

const DICAS = [
  "Boa luz, sem sombra em cima do papel",
  "Enquadre a folha inteira na foto",
  "Várias páginas? Uma foto de cada",
];

// Passo 1 (NM ONE EscanerDocumento.tsx:259-309).
export function EtapaFotografar(props: Props) {
  return (
    <div className="min-h-0 flex-1 overflow-y-auto">
      <div className="flex min-h-full flex-col items-center justify-center gap-7 px-6 py-10 text-center">
        <div className="max-w-md space-y-2">
          <h3 className="text-2xl font-semibold tracking-tight">Fotografe o documento</h3>
          <p className="text-sm text-muted-foreground">
            Cada foto vira uma página. No final sai um PDF só, com o papel branco e o texto nítido,
            pronto para a pasta do cliente.
          </p>
        </div>
        <Botoes {...props} />
        <ul className="grid w-full max-w-2xl gap-2 text-left sm:grid-cols-3">
          {DICAS.map((texto) => (
            <li
              key={texto}
              className="rounded-lg border bg-muted/40 px-3 py-2.5 text-xs text-muted-foreground"
            >
              {texto}
            </li>
          ))}
        </ul>
        {!props.celular && (
          <p className="text-[11px] text-muted-foreground">
            No celular, este botão abre a câmera direto. Entre na plataforma pelo navegador do
            celular.
          </p>
        )}
      </div>
    </div>
  );
}

function Botoes({ celular, carregando, aoAbrirCamera, aoAbrirGaleria }: Props) {
  const rotuloDaGaleria = celular ? "Escolher da galeria" : "Escolher fotos do documento";
  return (
    <div className="flex w-full flex-col gap-2.5 sm:w-auto sm:flex-row">
      {celular && (
        <Button className="h-12 px-6" onClick={aoAbrirCamera} disabled={carregando}>
          {carregando ? "Abrindo…" : "Abrir a câmera"}
        </Button>
      )}
      <Button
        variante={celular ? "contorno" : "padrao"}
        className="h-12 px-6"
        onClick={aoAbrirGaleria}
        disabled={carregando}
      >
        {carregando && !celular ? "Abrindo…" : rotuloDaGaleria}
      </Button>
    </div>
  );
}
