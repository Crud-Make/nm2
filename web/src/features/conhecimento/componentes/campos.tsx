import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

export const AREA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 font-mono text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

export const FORMATO_DO_FAQ =
  "## Pergunta: Quais documentos levo?\n## Resposta: RG, CPF e comprovante de residência.";

export function CampoNome({
  id,
  valor,
  aoMudar,
}: {
  id: string;
  valor: string;
  aoMudar: (v: string) => void;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>Nome</Label>
      <Input
        id={id}
        value={valor}
        maxLength={200}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

interface PropsDoTexto {
  id: string;
  rotulo: string;
  valor: string;
  faq: boolean;
  aoMudar: (v: string) => void;
}

export function CampoTexto({ id, rotulo, valor, faq, aoMudar }: PropsDoTexto) {
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>{rotulo}</Label>
      {faq && (
        <p className="text-xs text-muted-foreground">
          Uma pergunta por bloco, neste formato:
          <code className="mt-1 block whitespace-pre-wrap">
            {FORMATO_DO_FAQ}
          </code>
        </p>
      )}
      <textarea
        id={id}
        rows={10}
        className={AREA}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

export function CampoSoDirecao({
  id,
  valor,
  aoMudar,
}: {
  id: string;
  valor: boolean;
  aoMudar: (v: boolean) => void;
}) {
  return (
    <label htmlFor={id} className="flex items-center gap-2 text-sm">
      <input
        id={id}
        type="checkbox"
        checked={valor}
        onChange={(e) => aoMudar(e.target.checked)}
      />
      Só a direção
    </label>
  );
}
