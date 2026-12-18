def compare_numeric(left, right):
    return {"same_value": left["sum"] == right["sum"],
            "same_encoding": left["digits"] == right["digits"],
            "linguistic_relation_established": False}
