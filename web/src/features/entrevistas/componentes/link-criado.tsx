import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { dataPorExtenso, linkAbsoluto } from "../formatacao";
import type { CandidatoCriado } from "../rotulos";

export function LinkCriado({
  criado,
  aoFechar,
}: {
  criado: CandidatoCriado;
  aoFechar: () => void;
}) {
  const link = linkAbsoluto(criado.link);
  return (
    <div className="space-y-4">
      <h2 id="titulo-cadastro" className="font-semibold">
        Link do candidato
      </h2>
      <p className="text-sm text-muted-foreground">
        Envie este link ao candidato. Ele tira a foto do nome escrito à mão e da assinatura. O link
        aparece só agora e vale até {dataPorExtenso(criado.linkExpiraEm)}.
      </p>
      <Copiar link={link} />
      <div className="flex justify-end">
        <Button onClick={aoFechar}>Fechar</Button>
      </div>
    </div>
  );
}

function Copiar({ link }: { link: string }) {
  const [copiado, setCopiado] = useState<"sim" | "falhou">();
  const copiar = () =>
    void navigator.clipboard.writeText(link).then(
      () => setCopiado("sim"),
      () => setCopiado("falhou"),
    );
  return (
    <div className="space-y-2">
      <div className="flex gap-2">
        <Input readOnly value={link} aria-label="Link do candidato" className="font-mono text-xs" />
        <Button variante="contorno" onClick={copiar}>
          {copiado === "sim" ? "Link copiado" : "Copiar link"}
        </Button>
      </div>
      {copiado === "falhou" && (
        <p role="alert" className="text-xs text-destructive">
          Não deu para copiar. Selecione o link acima e copie.
        </p>
      )}
    </div>
  );
}
