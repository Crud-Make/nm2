import { useState } from "react";

import { Button } from "@/ui/button";

import { useEscritasDeCampo, type Campo } from "../../api/campos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { plural } from "./config";

// sem valores sai na hora; com valores o servidor responde 409 e só apaga com confirmar=true
export function ApagarCampo({ campo, aoApagar }: { campo: Campo; aoApagar: () => void }) {
  const { apagar } = useEscritasDeCampo();
  const [valores, setValores] = useState<number>();
  const pedir = (confirmar: boolean) =>
    apagar.mutate(
      { id: campo.id, confirmar },
      {
        onSuccess: (r) => {
          if (r.apagado) aoApagar();
          else setValores(r.valores);
        },
      },
    );
  return (
    <div className="flex flex-col gap-2 border-t pt-3">
      {valores === undefined ? (
        <Button
          variante="contorno"
          className="h-8 self-start"
          disabled={apagar.isPending}
          onClick={() => pedir(false)}
        >
          Apagar campo
        </Button>
      ) : (
        <Confirmacao
          valores={valores}
          ocupado={apagar.isPending}
          aoConfirmar={() => pedir(true)}
          aoDesistir={() => setValores(undefined)}
        />
      )}
      <ErroPerto texto={mensagemDoErro(apagar.error)} />
    </div>
  );
}

function Confirmacao(p: {
  valores: number;
  ocupado: boolean;
  aoConfirmar: () => void;
  aoDesistir: () => void;
}) {
  return (
    <div role="alertdialog" aria-label="Confirmar apagar" className="flex flex-col gap-2">
      <p className="text-[13px]">
        Este campo tem {plural(p.valores, "valor", "valores")}. Apagar mesmo assim?
      </p>
      <p className="text-xs text-muted-foreground">
        Ele vai para a lixeira com os valores e volta com eles se for restaurado.
      </p>
      <div className="flex gap-2">
        <Button className="h-8" disabled={p.ocupado} onClick={p.aoConfirmar}>
          Apagar mesmo assim
        </Button>
        <Button variante="contorno" className="h-8" onClick={p.aoDesistir}>
          Manter campo
        </Button>
      </div>
    </div>
  );
}
