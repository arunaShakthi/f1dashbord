"""
Database Integration Module

This module handles database operations for storing transformed F1 data.
It includes batch processing, transaction support, and data validation.
"""

import logging
import psycopg2
from psycopg2.extras import RealDictCursor, execute_values
from psycopg2.pool import SimpleConnectionPool
from typing import List, Dict, Any, Optional, Tuple
from datetime import datetime
import json
from contextlib import contextmanager

from data_transformer import DataTransformer

logger = logging.getLogger(__name__)


class DatabaseIntegration:
    """Handles database operations for F1 data storage"""
    
    def __init__(self, connection_params: Dict[str, Any]):
        self.connection_params = connection_params
        self.transformer = DataTransformer()
        self.connection_pool = None
        self._initialize_connection_pool()
    
    def _initialize_connection_pool(self):
        """Initialize database connection pool"""
        try:
            self.connection_pool = SimpleConnectionPool(
                minconn=1,
                maxconn=10,
                **self.connection_params
            )
            logger.info("Database connection pool initialized successfully")
        except Exception as e:
            logger.error(f"Failed to initialize connection pool: {e}")
            raise
    
    @contextmanager
    def get_connection(self):
        """Get database connection from pool"""
        conn = None
        try:
            conn = self.connection_pool.getconn()
            yield conn
        except Exception as e:
            if conn:
                conn.rollback()
            logger.error(f"Database connection error: {e}")
            raise
        finally:
            if conn:
                self.connection_pool.putconn(conn)
    
    def insert_race_data(self, race_data: Dict[str, Any]) -> Optional[int]:
        """Insert race data into database"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # Check if race already exists
                    cursor.execute(
                        "SELECT id FROM races WHERE id = %s",
                        (race_data['id'],)
                    )
                    if cursor.fetchone():
                        logger.warning(f"Race {race_data['id']} already exists, skipping insert")
                        return race_data['id']
                    
                    # Insert race data
                    cursor.execute("""
                        INSERT INTO races (id, name, track, country, country_code, date, session_type, weather, created_at, updated_at)
                        VALUES (%(id)s, %(name)s, %(track)s, %(country)s, %(country_code)s, %(date)s, %(session_type)s, %(weather)s, %(created_at)s, %(updated_at)s)
                        RETURNING id
                    """, race_data)
                    
                    race_id = cursor.fetchone()[0]
                    conn.commit()
                    logger.info(f"Successfully inserted race {race_id}")
                    return race_id
                    
        except Exception as e:
            logger.error(f"Failed to insert race data: {e}")
            raise
    
    def insert_constructor_data(self, constructor_data: Dict[str, Any]) -> Optional[int]:
        """Insert constructor data into database"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # Check if constructor already exists
                    cursor.execute(
                        "SELECT id FROM constructors WHERE name = %s",
                        (constructor_data['name'],)
                    )
                    existing = cursor.fetchone()
                    
                    if existing:
                        # Update existing constructor
                        cursor.execute("""
                            UPDATE constructors 
                            SET logo = %(logo)s, color = %(color)s, points = %(points)s, 
                                position = %(position)s, updated_at = %(updated_at)s
                            WHERE name = %(name)s
                        """, constructor_data)
                        constructor_id = existing[0]
                        logger.info(f"Updated constructor {constructor_id}")
                    else:
                        # Insert new constructor
                        cursor.execute("""
                            INSERT INTO constructors (name, logo, color, points, position, created_at, updated_at)
                            VALUES (%(name)s, %(logo)s, %(color)s, %(points)s, %(position)s, %(created_at)s, %(updated_at)s)
                            RETURNING id
                        """, constructor_data)
                        constructor_id = cursor.fetchone()[0]
                        logger.info(f"Successfully inserted constructor {constructor_id}")
                    
                    conn.commit()
                    return constructor_id
                    
        except Exception as e:
            logger.error(f"Failed to insert constructor data: {e}")
            raise
    
    def insert_driver_data(self, driver_data: Dict[str, Any]) -> Optional[int]:
        """Insert driver data into database"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # Check if driver already exists
                    cursor.execute(
                        "SELECT id FROM drivers WHERE name = %s AND team_id = %s",
                        (driver_data['name'], driver_data['team_id'])
                    )
                    existing = cursor.fetchone()
                    
                    if existing:
                        # Update existing driver
                        cursor.execute("""
                            UPDATE drivers 
                            SET number = %(number)s, photo = %(photo)s, nationality = %(nationality)s,
                                points = %(points)s, position = %(position)s, updated_at = %(updated_at)s
                            WHERE name = %(name)s AND team_id = %(team_id)s
                        """, driver_data)
                        driver_id = existing[0]
                        logger.info(f"Updated driver {driver_id}")
                    else:
                        # Insert new driver
                        cursor.execute("""
                            INSERT INTO drivers (name, team_id, number, photo, nationality, points, position, created_at, updated_at)
                            VALUES (%(name)s, %(team_id)s, %(number)s, %(photo)s, %(nationality)s, %(points)s, %(position)s, %(created_at)s, %(updated_at)s)
                            RETURNING id
                        """, driver_data)
                        driver_id = cursor.fetchone()[0]
                        logger.info(f"Successfully inserted driver {driver_id}")
                    
                    conn.commit()
                    return driver_id
                    
        except Exception as e:
            logger.error(f"Failed to insert driver data: {e}")
            raise
    
    def batch_insert_lap_times(self, lap_times_data: List[Dict[str, Any]]) -> int:
        """Batch insert lap times data"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # Prepare data for batch insert
                    values = []
                    for lap_time in lap_times_data:
                        values.append((
                            lap_time['race_id'],
                            lap_time['driver_id'],
                            lap_time['lap_number'],
                            lap_time['time'],
                            lap_time['sector1'],
                            lap_time['sector2'],
                            lap_time['sector3'],
                            lap_time['position'],
                            lap_time['is_personal_best'],
                            lap_time['created_at']
                        ))
                    
                    # Use execute_values for efficient batch insert
                    execute_values(
                        cursor,
                        """
                        INSERT INTO lap_times (race_id, driver_id, lap_number, time, sector1, sector2, sector3, position, is_personal_best, created_at)
                        VALUES %s
                        ON CONFLICT (race_id, driver_id, lap_number) DO UPDATE SET
                            time = EXCLUDED.time,
                            sector1 = EXCLUDED.sector1,
                            sector2 = EXCLUDED.sector2,
                            sector3 = EXCLUDED.sector3,
                            position = EXCLUDED.position,
                            is_personal_best = EXCLUDED.is_personal_best
                        """,
                        values
                    )
                    
                    conn.commit()
                    logger.info(f"Successfully batch inserted {len(lap_times_data)} lap times")
                    return len(lap_times_data)
                    
        except Exception as e:
            logger.error(f"Failed to batch insert lap times: {e}")
            raise
    
    def batch_insert_telemetry(self, telemetry_data: List[Dict[str, Any]]) -> int:
        """Batch insert telemetry data"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # Prepare data for batch insert
                    values = []
                    for telemetry in telemetry_data:
                        values.append((
                            telemetry['race_id'],
                            telemetry['driver_id'],
                            telemetry['distance'],
                            telemetry['speed'],
                            telemetry['throttle'],
                            telemetry['brake'],
                            telemetry['gear'],
                            telemetry['rpm'],
                            telemetry['timestamp'],
                            telemetry['created_at']
                        ))
                    
                    # Use execute_values for efficient batch insert
                    execute_values(
                        cursor,
                        """
                        INSERT INTO telemetry (race_id, driver_id, distance, speed, throttle, brake, gear, rpm, timestamp, created_at)
                        VALUES %s
                        ON CONFLICT (race_id, driver_id, distance) DO UPDATE SET
                            speed = EXCLUDED.speed,
                            throttle = EXCLUDED.throttle,
                            brake = EXCLUDED.brake,
                            gear = EXCLUDED.gear,
                            rpm = EXCLUDED.rpm,
                            timestamp = EXCLUDED.timestamp
                        """,
                        values
                    )
                    
                    conn.commit()
                    logger.info(f"Successfully batch inserted {len(telemetry_data)} telemetry points")
                    return len(telemetry_data)
                    
        except Exception as e:
            logger.error(f"Failed to batch insert telemetry: {e}")
            raise
    
    def process_race_data(self, race_data: Dict[str, Any], drivers_data: List[Dict[str, Any]], 
                         constructors_data: List[Dict[str, Any]], lap_times_data: List[Dict[str, Any]], 
                         telemetry_data: List[Dict[str, Any]]) -> Dict[str, Any]:
        """Process complete race data with transaction support"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # Start transaction
                    cursor.execute("BEGIN")
                    
                    try:
                        # Insert race data
                        race_id = self.insert_race_data(race_data)
                        
                        # Insert constructors first (drivers depend on them)
                        constructor_ids = []
                        for constructor in constructors_data:
                            constructor_id = self.insert_constructor_data(constructor)
                            constructor_ids.append(constructor_id)
                        
                        # Update driver team_id references
                        for driver in drivers_data:
                            # Find matching constructor ID
                            for constructor in constructors_data:
                                if constructor['name'] == driver.get('team_name', ''):
                                    driver['team_id'] = constructor_ids[constructors_data.index(constructor)]
                                    break
                        
                        # Insert drivers
                        driver_ids = []
                        for driver in drivers_data:
                            driver_id = self.insert_driver_data(driver)
                            driver_ids.append(driver_id)
                        
                        # Update lap times and telemetry with correct driver IDs
                        for lap_time in lap_times_data:
                            # Find matching driver ID
                            for i, driver in enumerate(drivers_data):
                                if driver.get('abbreviation') == lap_time.get('driver_abbreviation', ''):
                                    lap_time['driver_id'] = driver_ids[i]
                                    break
                        
                        for telemetry in telemetry_data:
                            # Find matching driver ID
                            for i, driver in enumerate(drivers_data):
                                if driver.get('abbreviation') == telemetry.get('driver_abbreviation', ''):
                                    telemetry['driver_id'] = driver_ids[i]
                                    break
                        
                        # Batch insert lap times
                        lap_times_count = self.batch_insert_lap_times(lap_times_data)
                        
                        # Batch insert telemetry
                        telemetry_count = self.batch_insert_telemetry(telemetry_data)
                        
                        # Commit transaction
                        conn.commit()
                        
                        result = {
                            "race_id": race_id,
                            "constructors_inserted": len(constructor_ids),
                            "drivers_inserted": len(driver_ids),
                            "lap_times_inserted": lap_times_count,
                            "telemetry_points_inserted": telemetry_count,
                            "status": "success"
                        }
                        
                        logger.info(f"Successfully processed race data: {result}")
                        return result
                        
                    except Exception as e:
                        # Rollback transaction on error
                        conn.rollback()
                        logger.error(f"Transaction rolled back due to error: {e}")
                        raise
                        
        except Exception as e:
            logger.error(f"Failed to process race data: {e}")
            raise
    
    def get_race_data(self, race_id: int) -> Optional[Dict[str, Any]]:
        """Get complete race data from database"""
        try:
            with self.get_connection() as conn:
                with conn.cursor(cursor_factory=RealDictCursor) as cursor:
                    # Get race data
                    cursor.execute("""
                        SELECT * FROM races WHERE id = %s
                    """, (race_id,))
                    race = cursor.fetchone()
                    
                    if not race:
                        return None
                    
                    # Get drivers data
                    cursor.execute("""
                        SELECT d.*, c.name as team_name, c.color as team_color
                        FROM drivers d
                        JOIN constructors c ON d.team_id = c.id
                        WHERE d.id IN (
                            SELECT DISTINCT driver_id FROM lap_times WHERE race_id = %s
                        )
                    """, (race_id,))
                    drivers = cursor.fetchall()
                    
                    # Get constructors data
                    cursor.execute("""
                        SELECT * FROM constructors
                        WHERE id IN (
                            SELECT DISTINCT team_id FROM drivers
                            WHERE id IN (
                                SELECT DISTINCT driver_id FROM lap_times WHERE race_id = %s
                            )
                        )
                    """, (race_id,))
                    constructors = cursor.fetchall()
                    
                    # Get lap times data
                    cursor.execute("""
                        SELECT * FROM lap_times WHERE race_id = %s
                        ORDER BY driver_id, lap_number
                    """, (race_id,))
                    lap_times = cursor.fetchall()
                    
                    # Get telemetry data (sample)
                    cursor.execute("""
                        SELECT * FROM telemetry WHERE race_id = %s
                        ORDER BY driver_id, distance
                        LIMIT 1000
                    """, (race_id,))
                    telemetry = cursor.fetchall()
                    
                    return {
                        "race": dict(race),
                        "drivers": [dict(driver) for driver in drivers],
                        "constructors": [dict(constructor) for constructor in constructors],
                        "lap_times": [dict(lap_time) for lap_time in lap_times],
                        "telemetry": [dict(point) for point in telemetry]
                    }
                    
        except Exception as e:
            logger.error(f"Failed to get race data: {e}")
            raise
    
    def validate_data_consistency(self, race_id: int) -> Dict[str, Any]:
        """Validate data consistency for a race"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # Check for orphaned records
                    cursor.execute("""
                        SELECT COUNT(*) FROM lap_times lt
                        LEFT JOIN drivers d ON lt.driver_id = d.id
                        WHERE lt.race_id = %s AND d.id IS NULL
                    """, (race_id,))
                    orphaned_lap_times = cursor.fetchone()[0]
                    
                    cursor.execute("""
                        SELECT COUNT(*) FROM telemetry t
                        LEFT JOIN drivers d ON t.driver_id = d.id
                        WHERE t.race_id = %s AND d.id IS NULL
                    """, (race_id,))
                    orphaned_telemetry = cursor.fetchone()[0]
                    
                    # Check for missing data
                    cursor.execute("""
                        SELECT COUNT(*) FROM drivers d
                        LEFT JOIN lap_times lt ON d.id = lt.driver_id AND lt.race_id = %s
                        WHERE lt.driver_id IS NULL
                    """, (race_id,))
                    drivers_without_laps = cursor.fetchone()[0]
                    
                    return {
                        "race_id": race_id,
                        "orphaned_lap_times": orphaned_lap_times,
                        "orphaned_telemetry": orphaned_telemetry,
                        "drivers_without_laps": drivers_without_laps,
                        "is_consistent": orphaned_lap_times == 0 and orphaned_telemetry == 0
                    }
                    
        except Exception as e:
            logger.error(f"Failed to validate data consistency: {e}")
            raise
    
    def cleanup_old_data(self, days_old: int = 30) -> int:
        """Clean up old data to manage database size"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # Delete old telemetry data
                    cursor.execute("""
                        DELETE FROM telemetry 
                        WHERE created_at < NOW() - INTERVAL '%s days'
                    """, (days_old,))
                    telemetry_deleted = cursor.rowcount
                    
                    # Delete old lap times data
                    cursor.execute("""
                        DELETE FROM lap_times 
                        WHERE created_at < NOW() - INTERVAL '%s days'
                    """, (days_old,))
                    lap_times_deleted = cursor.rowcount
                    
                    conn.commit()
                    
                    total_deleted = telemetry_deleted + lap_times_deleted
                    logger.info(f"Cleaned up {total_deleted} old records")
                    return total_deleted
                    
        except Exception as e:
            logger.error(f"Failed to cleanup old data: {e}")
            raise
    
    def close(self):
        """Close database connection pool"""
        if self.connection_pool:
            self.connection_pool.closeall()
            logger.info("Database connection pool closed")
