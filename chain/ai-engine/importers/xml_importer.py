import xml.etree.ElementTree as ET

def entries(path):
    """Local trusted TEI input only; preserve entry XML."""
    for _,element in ET.iterparse(path,events=("end",)):
        if element.tag.split("}")[-1]=="entry":
            yield ET.tostring(element,encoding="unicode")
            element.clear()
