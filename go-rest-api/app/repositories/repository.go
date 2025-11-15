package repositories 

import (
    "database/sql"
    "log"
    "fmt"

    "konsin1988/go-rest-api/models"
)

type RevenueRepository struct {
    DB *sql.DB
}

func NewRevenueRepository(db *sql.DB) *RevenueRepository {
    return &RevenueRepository {DB: db}
}

func (r *RevenueRepository) Ping() error {
    return r.DB.Ping()
}

func (r *RevenueRepository) GetPlanByFrc(frc string) ([]models.RevenueStruct, error) {
    rows, err := r.DB.Query(`
        select frc, TO_CHAR(date_dt, 'YYYY-MM-DD'), amount
        from fin.revenue_plan_2025
        where frc=$1 and date_part('year', date_dt) = date_part('year', now());
        `, frc)
    if err != nil {
	return nil, err
    }
    defer rows.Close()
    
    var plans []models.RevenueStruct
    for rows.Next() {
        var p models.RevenueStruct
        if err := rows.Scan(&p.FRC, &p.DATE_DT, &p.AMOUNT); err != nil {
	    log.Println("Error reading row:", err)
	    continue
        }
        plans = append(plans, p)
    }
    return plans, nil
}

func (r *RevenueRepository) GetListFrc() ([]string, error) {
    rows, err := r.DB.Query(`
	select distinct frc 
	from fin.revenue_est_2025
	`)
    if err != nil {
	return nil, err
    }
    defer rows.Close()

    var frcList []string
    for rows.Next() {
	var p models.FrcList	
	if err := rows.Scan(&p.FRC); err != nil {
	    log.Println("Error reading row:", err)
	    continue
	}
	frcList = append(frcList, p.FRC)
    }
    return frcList, nil
}

func (r *RevenueRepository) GetFactByFrc(frc string) ([]models.FactStruct, error){
    rows, err := r.DB.Query(`
	select date_part('month', date_dt) as month, sum(amount) as month_amount
        from fin.revenue_fact
        where frc=$1 and date_part('year', date_dt) = date_part('year', now())
        group by frc, date_trunc('month', date_dt), date_part('month', date_dt)
        order by date_trunc('month', date_dt)
        `, frc)
    if err != nil {
	return nil, err
    }
    defer rows.Close()
    
    var plans []models.FactStruct
    for rows.Next() {
        var p models.FactStruct
        if err := rows.Scan(&p.MONTH, &p.MONTH_AMOUNT); err != nil {
	    log.Println("Error reading row:", err)
	    continue
        }
        plans = append(plans, p)
    }
    return plans, nil
}

func (r *RevenueRepository) GetFrcByUser(user string) ([]models.FrcUser, error){
    rows, err := r.DB.Query(`
	select frc, "user", login
	from fin.frc_user
	where login=$1
    `, user)
    if err != nil {
	return nil, err
    }

    var frcUserList []models.FrcUser
    for rows.Next() {
	var p models.FrcUser
	if err := rows.Scan(&p.FRC, &p.USER, &p.LOGIN); err != nil {
	    log.Println("Error reading row: ", err)
	    continue
	}
	frcUserList = append(frcUserList, p)
    }
    return frcUserList, nil
}

func (r *RevenueRepository) GetEstByFrc(frc string) ([]models.EstimateStruct, error){
    rows, err := r.DB.Query(`
        select id, frc, TO_CHAR(date_dt, 'YYYY-MM-DD'), to_char(estimate_date, 'YYYY-MM-DD'), est_amount, hcl_amount, contr_amount
	from fin.revenue_est_2025
        where frc=$1 and date_part('year', date_dt) = date_part('year', now()) 
	    and (estimate_date >= '2025-09-01' or estimate_date = date_dt)
	order by date_dt
    `, frc)
    if err != nil {
	return nil, err
    }

    var estList []models.EstimateStruct
    for rows.Next() {
	var p models.EstimateStruct
	if err := rows.Scan(&p.ID, &p.FRC, &p.DATE_DT, &p.ESTIMATE_DATE, &p.EST_AMOUNT, &p.HCL_AMOUNT, &p.CONTR_AMOUNT); err != nil {
	    log.Println("Error reading row: ", err)
	    continue
	} 
	estList = append(estList, p)
    }
    return estList, nil
}

func (r *RevenueRepository) UpdateEst(id int, field string, field_value int) error {
    query := fmt.Sprintf("UPDATE fin.revenue_est_2025 SET %s = $1 WHERE id = $2", field)
    _, err := r.DB.Exec(query, field_value, id)
    return err
}
