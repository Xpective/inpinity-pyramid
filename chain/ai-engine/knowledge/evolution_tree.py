def descendants(edges,root,limit=100):
    if not 1<=limit<=10000:
        raise ValueError("invalid limit")
    seen={root}
    queue=[root]
    result=[]
    while queue and len(result)<limit:
        parent=queue.pop(0)
        for edge in edges:
            child=edge["child"]
            if edge["parent"]==parent and child not in seen:
                seen.add(child)
                queue.append(child)
                result.append(edge)
                if len(result)==limit:
                    break
    return result
