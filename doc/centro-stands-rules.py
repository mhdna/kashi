# The user's 2026-12-24 Centro list as discount-list rules. Prints SQL that creates
# the list (inactive), its deals, stands and rules. First match wins.
import json
OUT=['CA0','CA1','CA2','CA3','CAMAY','CAJUN','CAJUL','CAAPR','EOC5','EF6','EL6']
EVERY=['RDC','RJ','RNV']
deals={'$2 each':2,'$3 each':3,'$5 each':5,'$7 each':7,'$10 each':10,'$20 each':20,'$25 each':25,'$30 each':30}
b1g2=['Men: buy 1 get 2 free','Lady: buy 1 get 2 free','Kids: buy 1 get 2 free']
stands=['50% stand','70% stand','$10 stand','Spring','Short sleeve','Long sleeve','$30 table','30% stand']
K=['Kids','Baby']; R=[]
def r(group,name,kinds,pct=0,deal=None,ask=None,**c): R.append(dict(group=group,name=name,kinds=kinds,pct=pct,deal=deal,ask=ask,**c))
M=['Men']; L=['Lady']
g='Men'
r(g,'Shoes 30%',M,30,sub=['Shoes'])
r(g,'Blazer 30%',M,30,sub=['Blazer'])
r(g,'Everywear set $25',M,deal='$25 each',sub=['Set'],pre=EVERY)
r(g,'Everywear shirt and pant 30%',M,30,sub=['Shirt','Pants'],pre=EVERY)
r(g,'EL6 set 50%',M,50,sub=['Set'],pre=['EL6'])
r(g,'COC shirt 50%',M,50,sub=['Shirt'],pre=['COC'])
r(g,'Classic shirt $10',M,deal='$10 each',sub=['Shirt'],words=['classic'])
r(g,'Bangladesh shirt 30%',M,30,sub=['Shirt'],origin=['Bangladesh'])
r(g,'Outlet shirt above $25: 70%',M,70,sub=['Shirt'],pre=OUT,over=2500)
r(g,'Outlet shirt $25 and under: 50%',M,50,sub=['Shirt'],pre=OUT)
r(g,'Jacket 30%',M,30,sub=['Jacket','Anorak'])
r(g,'Sport t-shirt 50%',M,50,sub=['Sport T-Shirt'])
r(g,'Pant 50%',M,50,sub=['Pants'])
r(g,'Jeans 30%',M,30,sub=['Jeans'])
r(g,'Polyester hoodie $5',M,deal='$5 each',sub=['Hoodie'],words=['polyester'])
r(g,'Hoodie 50%',M,50,sub=['Hoodie'])
r(g,'Sweater and sweatshirt: buy 1 get 2',M,deal=b1g2[0],sub=['Sweater','Sweatshirt'])
r(g,'Short 70%',M,70,sub=['Shorts','Sport Shorts'])
r(g,'Summer t-shirt and polo $5',M,deal='$5 each',sub=['T-Shirt','Polo'])
r(g,'Vest 30%',M,30,sub=['Vest & Gilet'])
g='Lady'
r(g,'Christmas 30%',L,30,words=['christmas'])
r(g,'Shoes 30%',L,30,sub=['Shoes'])
r(g,'Bra $2',L,deal='$2 each',sub=['Underwear'],words=['bra'])
r(g,'Everywear set $20',L,deal='$20 each',sub=['Set'],pre=EVERY)
r(g,'Legging 50%',L,50,sub=['Leggings'])
r(g,'Pant: 50% or $10 stand',L,50,ask=[('50% stand',50),('$10 stand','$10 each')],sub=['Pants'])
r(g,'Winter dress: 50% or 70% stand',L,50,ask=[('50% stand',50),('70% stand',70)],sub=['Dress'],words=['winter dress'])
r(g,'Jacket and coat 30%, outlet and Turkey',L,30,sub=['Jacket','Coat','Anorak'],pre=OUT)
r(g,'Jacket and coat 30%, outlet and Turkey',L,30,sub=['Jacket','Coat','Anorak'],origin=['Turkey'])
r(g,'Turkey 50%',L,50,origin=['Turkey'])
r(g,'Outlet, summer items 90%',L,90,sub=['Shorts','Sport Shorts','Swimwear'],pre=OUT)
r(g,'Outlet, winter items 50%',L,50,sub=['Sweater','Hoodie','Sweatshirt','Vest & Gilet'],pre=OUT)
r(g,'Outlet: winter 50%, summer 90%, spring buy 1 get 2',L,0,ask=[('Winter',50),('Summer',90),('Spring',b1g2[1])],pre=OUT,
  sub=['Blouse','Body','Dress','I-Shirt','Jeans','Overall & Romper','Polo','Set','Shirt','Skirt','Sport T-Shirt','T-Shirt','Pyjama','Robe'])
g='Kids'
LB1=['@LB1']
r(g,'Christmas 30%',K,30,words=['christmas'])
r(g,'X25MS2490 $5',K,deal='$5 each',pre=['X25MS2490'])
r(g,'Shoes 30%',K,30,sub=['Shoes'])
r(g,'Toy 30%',K,30,cat=['Toys'])
r(g,'EL6 LB1 30%',K,30,pre=LB1)
r(g,'Winter table over $30: $30 table or 30%',K,30,ask=[('$30 table','$30 each'),('30% stand',30)],origin=['China','Bangladesh'],over=3000,
  sub=['Jacket','Anorak','Coat','Vest & Gilet','Hoodie','Sweater','Sweatshirt','Overall & Romper','Set'])
r(g,'Winter table over $30: $30 table or 30%',K,30,ask=[('$30 table','$30 each'),('30% stand',30)],pre=OUT,over=3000,
  sub=['Jacket','Anorak','Coat','Vest & Gilet','Hoodie','Sweater','Sweatshirt','Overall & Romper','Set'])
r(g,'Jacket and vest 30%',K,30,sub=['Jacket','Anorak','Vest & Gilet'])
r(g,'EL6 set 30%',K,30,sub=['Set'],pre=['EL6'])
r(g,'Overall 30%',K,30,sub=['Overall & Romper'])
r(g,'Turkey newborn 50%',['Baby'],50,origin=['Turkey'])
r(g,'Baby set 30%',['Baby'],30,sub=['Set'])
r(g,'COC jeans 30%',K,30,sub=['Jeans'],pre=['COC'])
r(g,'COC hoodie and sweatshirt 50%',K,50,sub=['Hoodie','Sweatshirt'],pre=['COC'])
r(g,'China cargo pant 30%',K,30,sub=['Pants'],origin=['China'],words=['cargo'])
r(g,'School pant 50%',K,50,sub=['Pants'],words=['school'])
r(g,'Outlet jeans $7',K,deal='$7 each',sub=['Jeans'],pre=OUT)
r(g,'Bangladesh jeans $7',K,deal='$7 each',sub=['Jeans'],origin=['Bangladesh'])
r(g,'Outlet shirt S/S 90%',K,90,sub=['Shirt'],pre=OUT,words=['s/s'])
r(g,'Outlet shirt L/S $3',K,deal='$3 each',sub=['Shirt'],pre=OUT,words=['l/s'])
r(g,'Outlet shirt, sleeve not in the name: S/S 90%, L/S $3',K,0,ask=[('Short sleeve',90),('Long sleeve','$3 each')],sub=['Shirt'],pre=OUT)
r(g,'China shirt 30%',K,30,sub=['Shirt'],origin=['China'])
r(g,'BNV shirt 30%',K,30,sub=['Shirt'],pre=['BNV'])
r(g,'Bangladesh hoodie, sweatshirt, sweater: buy 1 get 2',K,deal=b1g2[2],sub=['Hoodie','Sweatshirt','Sweater'],origin=['Bangladesh'])
r(g,'CDC 30%',K,30,pre=['CDC'])
r(g,'Pant 50%',K,50,sub=['Pants'])
r(g,'Summer collection 70%',K,70,sub=['T-Shirt','Sport T-Shirt','Polo','Shorts','Sport Shorts','Swimwear'])
q=lambda s:"'"+s.replace("'","''")+"'"
arr=lambda v:"ARRAY["+','.join(q(x) for x in v)+"]::text[]" if v else "'{}'::text[]"
if __name__=='__main__':
    p=print
    p("DO $body$ DECLARE lst bigint; g bigint; r bigint; BEGIN")
    p("INSERT INTO discount_lists(name,is_active,valid_from,valid_to) VALUES ('Centro stands',false,now(),'2027-12-31') RETURNING id INTO lst;")
    for n,c in deals.items(): p(f"INSERT INTO deals(name,kind,buy_qty,get_qty,percent,bundle_price) VALUES ({q(n)},'bundle_price',1,0,0,{c*100});")
    for n in b1g2: p(f"INSERT INTO deals(name,kind,buy_qty,get_qty,percent,bundle_price) VALUES ({q(n)},'buy_get',1,2,100,0);")
    for i,s in enumerate(stands): p(f"INSERT INTO sale_options(name,sort_order) VALUES ({q(s)},{10+i}) ON CONFLICT DO NOTHING;")
    last=None; gi=0
    for i,x in enumerate(R):
        if x['group']!=last:
            p(f"INSERT INTO discount_list_rule_groups(discount_list_id,position,name) VALUES (lst,{gi},{q(x['group'])}) RETURNING id INTO g;"); gi+=1; last=x['group']
        pre="(SELECT array_agg(upper(code) ORDER BY code) FROM products WHERE upper(code) LIKE 'EL6%-LB1')" if x.get('pre')==LB1 else arr(x.get('pre'))
        d=f"(SELECT id FROM deals WHERE name={q(x['deal'])})" if x['deal'] else 'NULL'
        p(f"INSERT INTO discount_list_rules(discount_list_id,group_id,position,name,kinds,categories,sub_categories,origins,code_prefixes,name_words,over_price,discount,deal_id,ask_options) VALUES (lst,g,{i},{q(x['name'])},{arr(x['kinds'])},{arr(x.get('cat'))},{arr(x.get('sub'))},{arr(x.get('origin'))},{pre},{arr(x.get('words'))},{x.get('over','NULL')},{x['pct']},{d},{'true' if x['ask'] else 'false'}) RETURNING id INTO r;")
        for name,v in x['ask'] or []:
            p(f"INSERT INTO discount_list_rule_options(rule_id,sale_option_id,discount,deal_id) VALUES (r,(SELECT id FROM sale_options WHERE name={q(name)}),{v if isinstance(v,int) else 0},{'NULL' if isinstance(v,int) else '(SELECT id FROM deals WHERE name='+q(v)+')'});")
    p("END $body$;")
