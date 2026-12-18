def relationship(parent,child,source,locator):
    if not all(isinstance(v,str) and v.strip() for v in (parent,child,source,locator)) or parent==child:
        raise ValueError("invalid relationship")
    return {"parent":parent,"child":child,"source":source,"locator":locator,"status":"hypothesis"}
