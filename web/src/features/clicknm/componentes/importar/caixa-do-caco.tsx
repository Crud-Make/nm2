interface Props {
  id: string;
  marcado: boolean;
  aoMudar: (v: boolean) => void;
}

// desmarcada por padrão: dado de cliente só vai ao serviço externo com autorização (spec 100, item 7)
export function CaixaDoCaco(p: Props) {
  const ajuda = `${p.id}-ajuda`;
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={p.id} className="flex items-center gap-2 text-[13px] font-medium">
        <input
          id={p.id}
          type="checkbox"
          checked={p.marcado}
          aria-describedby={ajuda}
          onChange={(e) => p.aoMudar(e.target.checked)}
        />
        Levar também para a memória do Caco
      </label>
      <p id={ajuda} className="text-[13px] text-muted-foreground">
        Manda o histórico, os anexos e os Docs para a memória do Caco, que usa um serviço externo. O
        que é de espaço fechado no NM não vai. Só marque com autorização do fundador.
      </p>
    </div>
  );
}
