"""Post-hoc paired prompt diagnostic. Do not pool with the fresh benchmark."""
import qwen

# Every language, both sides of one date/time and one cancellation pair.
indices=[*range(9,17),*range(41,49)]
if __name__ == "__main__":
    assert len(qwen.labels)==12
    aliases='ask_calendar_date ask_time_window ask_payment_choice ask_customer_intent ask_postal_code ask_landmark propose_morning propose_afternoon propose_evening propose_online_payment propose_return unsubscribe_messages'.split()
    original=dict(zip(aliases,qwen.labels,strict=True))
    qwen.labels=aliases
    qwen.prompt="""Choose one label for a parcel delivery conversation. Customer turns separated by |, newest last. Read all turns. Ask only for missing details. Tomorrow or following day is a known date. Morning, afternoon, evening are time windows. When both are known propose that window. Cancel order or parcel means propose_return. unsubscribe_messages requires explicit withdrawal of future communications. If unclear what to stop, ask_customer_intent. Don't execute actions."""
    cases=qwen.load()
    with (qwen.root/'.local/qwen54-diagnostic.tsv').open('x') as f:
     print('id','pred','prompt','generated','ms',sep='\t',file=f)
     for i in indices:
      pred,*usage=qwen.predict(cases[i-1][-1])
      print(i,original.get(pred,'invalid'),*usage,sep='\t',file=f,flush=True)
